# Icona

`icon.svg` è la sorgente unica. `icon-maskable.svg` è la variante a tutto campo, con il disegno ridotto dentro l'area di sicurezza (80%).

Rigenera i file in `public/` dopo ogni modifica (`apple-touch-icon` usa la variante maskable perché iOS arrotonda da solo gli angoli):

```bash
cp icon.svg ../public/favicon.svg
docker run --rm -v $PWD:/w -v $PWD/../public:/out -w /w alpine sh -c '
apk add -q rsvg-convert imagemagick &&
rsvg-convert -w 180 icon-maskable.svg -o /out/apple-touch-icon.png &&
rsvg-convert -w 192 icon.svg -o /out/icon-192.png &&
rsvg-convert -w 512 icon.svg -o /out/icon-512.png &&
rsvg-convert -w 512 icon-maskable.svg -o /out/icon-maskable-512.png &&
for s in 16 32 48; do rsvg-convert -w $s icon.svg -o /tmp/f$s.png; done &&
magick /tmp/f16.png /tmp/f32.png /tmp/f48.png /out/favicon.ico &&
chown -R '"$(id -u):$(id -g)"' /out'
```
