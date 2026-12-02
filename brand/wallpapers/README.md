# Fondos de pantalla de Familista

Fondos decorativos dibujados a mano (mismo trazo que iconos, ilustraciones y pegatinas). Dan calidez sin quitar legibilidad: la decoración forma un **marco irregular** alrededor del contenido y la **zona segura**, donde van textos y tarjetas, queda vacía o casi (como mucho un 8 % de tinta; hoy el máximo medido es un 0,4 %, los renglones de `carta`).

Generados por `go run ./brand/tools/cmd/wallpapers` (desde la raíz del repo). No editar los SVG a mano.
`wallpapers-sheet.png` muestra cada fondo con una UI simulada encima; la línea discontinua en lacre marca la zona segura.

## Archivos

`<pantalla>-<tema>-<formato>.svg`

- Tema: `light` (fondo `theme.light.bg` de los tokens), `dark` (fondo `theme.dark.bg` de los tokens, #081431), `hc` (alto contraste: solo contornos al 16 %, casi apagado).
- Formato: `desktop` 1920 × 1080 y `mobile` 1080 × 2340. Todos pesan menos de 40 KB.

| Pantalla | Qué es | Zona segura escritorio (x, y, ancho, alto) | Zona segura móvil | `background-position` |
|---|---|---|---|---|
| `acceso` | Entrar / crear cuenta. Noche de Reyes: las cartas vuelan desde las tres coronas hasta la ventana de casa, con luna y estrellas | 620, 130, 680, 800 | 60, 560, 960, 1360 | `center center` |
| `inicio` | Casa de la familia. Guirnalda arriba; lazo y regalo en las esquinas de abajo | 140, 200, 1640, 800 | 48, 440, 984, 1720 | `center top` |
| `carta` | Carta de un miembro. Renglones tenues, doble margen en lacre y garabatos en los márgenes | 320, 110, 1280, 890 | 108, 360, 924, 1800 | `left top` |
| `invitacion` | Invitar / unirse. Llega un sobre hasta una puerta entreabierta con luz, felpudo y maceta | 600, 120, 720, 800 | 60, 480, 960, 1100 | `center bottom` |
| `ajustes` | Ajustes. Solo una corona pequeña en la esquina | 100, 90, 1640, 860 | 48, 200, 984, 1900 | `right bottom` |
| `vacio` | 404, sin conexión, página vacía. Horizonte, estela con bucle y avión de papel posado | 560, 140, 800, 720 | 60, 440, 960, 1500 | `center bottom` |
| `familia` | Familia, personas, nueva familia. Muñecos de papel cogidos de la mano entre dos casas, guirnalda de corazones | 140, 110, 1640, 740 | 48, 330, 984, 1760 | `center bottom` |
| `perfil` | Perfil. Polaroids con estrella, insignia con lazo y cinta ondulada | 300, 120, 1320, 840 | 48, 380, 984, 1560 | `center top` |
| `sugerencias` | Sugerencias. Globos de diálogo, bombillas y un sobre con su estela | 240, 110, 1440, 840 | 48, 360, 984, 1700 | `center top` |
| `ocasiones` | Ocasiones. Calendarios, velas, regalos, coronas y confeti en los bordes | 240, 110, 1440, 840 | 48, 360, 984, 1700 | `center top` |

Las coordenadas están en píxeles del lienzo del SVG. El móvil está pensado a 3× (1080 px ≈ 360–400 px CSS).

## Uso en CSS

```css
.fondo {
  background-color: var(--color-bg);
  background-repeat: no-repeat;
  background-size: cover;
  background-position: center center; /* según la tabla */
  background-image: url("/wallpapers/acceso-light-desktop.svg");
}
@media (max-aspect-ratio: 4/5) {
  .fondo { background-image: url("/wallpapers/acceso-light-mobile.svg"); }
}
[data-theme="dark"] .fondo { background-image: url("/wallpapers/acceso-dark-desktop.svg"); }
@media (max-aspect-ratio: 4/5) {
  [data-theme="dark"] .fondo { background-image: url("/wallpapers/acceso-dark-mobile.svg"); }
}
@media (prefers-contrast: more) {
  .fondo { background-image: url("/wallpapers/acceso-hc-desktop.svg"); }
}
@media (forced-colors: active) {
  .fondo { background-image: none; }
}
```

## Reglas

1. Un fondo por pantalla; nunca junto al patrón `estrellas` en la misma vista.
2. Textos y tarjetas siempre dentro de la zona segura. Si el diseño no cabe, usa tarjetas con superficie opaca (`surface`).
3. En `dark-hc`, sin fondo (`background-image: none`): el `hc` actual está pensado para fondo claro.
4. Decorativo: aplícalo con CSS, nunca como `<img>`, para que los lectores de pantalla lo ignoren.
5. Estáticos: no hay animación. Si algún día se anima, solo con `prefers-reduced-motion: no-preference`.

## Marco irregular

Cada pantalla, además de su escena, rodea el contenido con un marco de detalle (`frame.go`, `frames` por pantalla):

- Profundidad distinta en cada borde, con racimos y huecos (curvas suaves con semilla): no es un borde uniforme.
- Más grande y denso en el borde del lienzo; más pequeño y escaso hacia el contenido. Los motivos grandes y medianos van en la capa cercana, la textura (rayado, ondas, ramitas, aros, destellos) en la lejana.
- Cada motivo se encoge hasta caber en el hueco que queda hasta la zona segura: ninguno la toca.
- Tests (`go test ./brand/tools/cmd/wallpapers`, necesitan `rsvg-convert`): la tinta de cualquier tesela de la zona segura no pasa del 8 %, y ninguna banda de borde (entre el lienzo y la zona segura) queda vacía (mínimo 2 % de píxeles con tinta).

## Fondos de tema (navidad y ocasiones)

Además de las diez pantallas, hay cinco temas, uno por conjunto (claro, oscuro, hc × escritorio, móvil), con la misma zona segura genérica y conservadora para que sirvan en cualquier pantalla: escritorio `220, 130, 1480, 820`, móvil `54, 400, 972, 1780`. Los tests y la hoja (`wallpapers-sheet.png`) los cubren igual que al resto.

| Tema | Qué es | Cuándo |
|---|---|---|
| `navidad` | Abetos con bolas, acebo, bastones, regalos, etiquetas, copos y las tres coronas de los Reyes; guirnalda de bolas arriba | Del 1 de diciembre al 6 de enero (día de Europe/Madrid), en todas las pantallas de la app |
| `cumpleanos` | Tarta con vela, globos rojos y dorados, velas, regalos y confeti; banderines arriba | Ocasión con «cumple»/«cumpleaños» en el nombre, o con un perfil asociado |
| `boda` | Anillos entrelazados, campanas con lazo, flores y corazones | Ocasión con «boda» |
| `bebe` | Sonajero, nubes, calcetines y luna con estrellas | Ocasión con «bebé», «nacimiento» o «bautizo» |
| `amigo-invisible` | Sobres y cajas misteriosas con interrogación, regalos y preguntas sueltas | Ocasión con «amigo invisible» |
