package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the distroless image has no zoneinfo

	"github.com/SherClockHolmes/webpush-go"
)

// Lead is how far ahead releases are announced.
const Lead = 7 * 24 * time.Hour

// Message is the JSON payload the service worker turns into a notification.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// URL opens when the notification is tapped; Image is the film cover, if any.
	URL   string `json:"url"`
	Image string `json:"image,omitempty"`
	Tag   string `json:"tag,omitempty"`
}

// Sender delivers one message to one subscription. Gone reports a subscription the
// push service no longer knows (404/410), which is then deleted.
type Sender interface {
	Send(ctx context.Context, s Subscription, m Message) (gone bool, err error)
}

// VAPID sends through the browsers' push services, signed with the VAPID keys.
type VAPID struct {
	PublicKey, PrivateKey, Subject string
}

func (v VAPID) Configured() bool { return v.PublicKey != "" && v.PrivateKey != "" }

func (v VAPID) Send(ctx context.Context, s Subscription, m Message) (bool, error) {
	body, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	sub := &webpush.Subscription{Endpoint: s.Endpoint, Keys: webpush.Keys{P256dh: s.Keys.P256dh, Auth: s.Keys.Auth}}
	resp, err := webpush.SendNotificationWithContext(ctx, body, sub, &webpush.Options{
		Subscriber:      v.Subject,
		VAPIDPublicKey:  v.PublicKey,
		VAPIDPrivateKey: v.PrivateKey,
		TTL:             int((24 * time.Hour).Seconds()),
		Urgency:         webpush.UrgencyNormal,
	})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 404 || resp.StatusCode == 410:
		return true, nil
	case resp.StatusCode >= 300:
		return false, fmt.Errorf("push service answered %s", resp.Status)
	}
	return false, nil
}

// Job announces, once a day after Hour in Loc, the unseen films released in Lead.
// Days missed while the API was down are caught up on the next run.
type Job struct {
	Store    Store
	Sender   Sender
	Loc      *time.Location
	Hour     int
	BasePath string // public prefix for the URLs in the payload
	Now      func() time.Time
}

// Run checks every few minutes until ctx is done.
func (j *Job) Run(ctx context.Context) {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		if err := j.Tick(ctx); err != nil && ctx.Err() == nil {
			slog.Error("push job", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func day(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }

// Tick runs today's announcement if it is due and not done yet.
func (j *Job) Tick(ctx context.Context) error {
	now := j.Now().In(j.Loc)
	if now.Hour() < j.Hour {
		return nil
	}
	today := day(now)
	last, ok, err := j.Store.LastRun(ctx)
	if err != nil {
		return err
	}
	if !ok {
		last = today.AddDate(0, 0, -1)
	}
	if !last.Before(today) {
		return nil
	}
	// Releases a week after each day since the last run; never ones already out.
	from := last.AddDate(0, 0, 8)
	if from.Before(today) {
		from = today
	}
	films, err := j.Store.Due(ctx, from, today.AddDate(0, 0, 7))
	if err != nil {
		return err
	}
	byOwner := map[string][]DueFilm{}
	var owners []string
	for _, f := range films {
		if _, seen := byOwner[f.Owner]; !seen {
			owners = append(owners, f.Owner)
		}
		byOwner[f.Owner] = append(byOwner[f.Owner], f)
	}
	var failed error
	for _, owner := range owners {
		list := byOwner[owner]
		if _, err := j.notify(ctx, owner, j.message(today, list)); err != nil {
			// Not marked sent and the day stays open: retried on the next tick.
			failed = fmt.Errorf("notify %s: %w", owner, err)
			continue
		}
		ids := make([]int64, len(list))
		for i, f := range list {
			ids[i] = f.ID
		}
		if err := j.Store.MarkSent(ctx, ids); err != nil {
			return err
		}
	}
	if failed != nil {
		return failed
	}
	return j.Store.SetLastRun(ctx, today)
}

// notify sends m to every subscription of owner and reports how many received it;
// it fails only if none did because of a delivery error (expired ones are just dropped).
func (j *Job) notify(ctx context.Context, owner string, m Message) (int, error) {
	subs, err := j.Store.Subscriptions(ctx, owner)
	if err != nil {
		return 0, err
	}
	var delivered int
	var lastErr error
	for _, s := range subs {
		gone, err := j.Sender.Send(ctx, s, m)
		switch {
		case gone:
			if err := j.Store.DeleteEndpoint(ctx, s.Endpoint); err != nil {
				return delivered, err
			}
		case err != nil:
			lastErr = err
		default:
			delivered++
		}
	}
	if delivered == 0 && lastErr != nil {
		return 0, lastErr
	}
	return delivered, nil
}

var months = [...]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio",
	"agosto", "settembre", "ottobre", "novembre", "dicembre"}

func when(today, release time.Time) string {
	date := fmt.Sprintf("%d %s", release.Day(), months[release.Month()-1])
	switch n := int(release.Sub(today).Hours() / 24); n {
	case 7:
		return "tra una settimana, il " + date
	case 0:
		return "oggi"
	case 1:
		return "domani"
	default:
		return "tra " + strconv.Itoa(n) + " giorni, il " + date
	}
}

// message is one notification per run: the film itself, or a summary of several.
func (j *Job) message(today time.Time, list []DueFilm) Message {
	if len(list) == 1 {
		f := list[0]
		m := Message{
			Title: f.Name,
			Body:  "Esce " + when(today, f.ReleaseDate),
			URL:   j.BasePath + "/films/" + f.Slug,
			Tag:   "film-" + strconv.FormatInt(f.ID, 10),
		}
		if f.HasCover {
			m.Image = j.BasePath + "/api/films/" + strconv.FormatInt(f.ID, 10) + "/thumbnail?v=" +
				strconv.FormatInt(f.UpdatedAt.UnixMilli(), 10)
		}
		return m
	}
	names := make([]string, len(list))
	for i, f := range list {
		names[i] = f.Name
	}
	return Message{
		Title: strconv.Itoa(len(list)) + " uscite tra una settimana",
		Body:  strings.Join(names, " · "),
		URL:   j.BasePath + "/?upcoming=true",
		Tag:   "uscite-" + today.Format(time.DateOnly),
	}
}

// Test sends a sample notification to owner's devices (the "Prova" button).
func (j *Job) Test(ctx context.Context, owner string) error {
	n, err := j.notify(ctx, owner, Message{
		Title: "CinefiloDelCazzo",
		Body:  "Le notifiche funzionano: ti avviso una settimana prima delle uscite.",
		URL:   j.BasePath + "/",
		Tag:   "test",
	})
	if err == nil && n == 0 {
		err = errors.New("nessun dispositivo iscritto: riattiva le notifiche")
	}
	return err
}
