# Fondos de pantalla de Familista

Fondos decorativos dibujados a mano (mismo trazo que iconos, ilustraciones y pegatinas). Dan calidez sin quitar legibilidad: cada fondo es una **escena compuesta** alrededor del contenido y la **zona segura**, donde van textos y tarjetas, queda vacía o casi (como mucho un 8 % de tinta; los renglones de `carta` son lo único que entra).

Generados por `go run ./brand/tools/cmd/wallpapers` (desde la raíz del repo). No editar los SVG a mano.
`wallpapers-sheet.png` muestra cada fondo con una UI simulada encima; la línea discontinua en lacre marca la zona segura.

## Archivos

`<pantalla>-<tema>-<formato>.svg`

- Tema: `light` (fondo `theme.light.bg` de los tokens), `dark` (fondo `theme.dark.bg` de los tokens, #081431), `hc` (alto contraste: solo contornos al 16 %, casi apagado).
- Formato: `desktop` 1920 × 1080 y `mobile` 1080 × 2340. Todos pesan menos de 40 KB.

| Pantalla | Qué es | Zona segura escritorio (x, y, ancho, alto) | Zona segura móvil | `background-position` |
|---|---|---|---|---|
| `acceso` | Entrar / crear cuenta. Noche de Reyes: la casa encendida (protagonista) recibe las cartas que vuelan desde las tres coronas en una estela que rodea el formulario | 620, 130, 680, 800 | 60, 560, 960, 1360 | `center center` |
| `inicio` | Casa de la familia. Corona grande arriba a la izquierda con banderines por el borde superior; una estela baja por la derecha hasta el regalo | 140, 200, 1640, 800 | 48, 440, 984, 1720 | `center top` |
| `carta` | Carta de un miembro. Renglones tenues y doble margen en lacre; lápiz protagonista con un trazo rojo, sello de lacre y sobre | 320, 110, 1280, 890 | 108, 360, 924, 1800 | `left top` |
| `invitacion` | Invitar / unirse. Puerta entreabierta con luz (protagonista); un sobre baja con su estela hasta el felpudo | 600, 120, 720, 800 | 60, 480, 960, 1100 | `center bottom` |
| `ajustes` | Ajustes. Casi nada: una corona al final de una estela corta en la esquina y un destello en la opuesta | 100, 90, 1640, 860 | 48, 200, 984, 1900 | `right bottom` |
| `vacio` | 404, sin conexión, página vacía. El avión de papel (protagonista) aterriza tras una estela con bucle; horizonte con hierba y una estrella | 560, 140, 800, 720 | 60, 440, 960, 1500 | `center bottom` |
| `familia` | Familia, personas, nueva familia. Muñecos de papel caminan hacia la casa en la colina (protagonista); guirnalda de corazones arriba | 140, 110, 1640, 740 | 48, 330, 984, 1760 | `center bottom` |
| `perfil` | Perfil. Polaroid grande (protagonista) con una cinta ondulada al pie, insignia con lazo y una polaroid pequeña | 300, 120, 1320, 840 | 48, 380, 984, 1560 | `center top` |
| `sugerencias` | Sugerencias. Bombilla encendida (protagonista) con una estela que pasa por un sobre hasta dos globos de diálogo | 240, 110, 1440, 840 | 48, 360, 984, 1700 | `center top` |
| `ocasiones` | Ocasiones. Calendario (protagonista) con una cinta hasta la vela y un regalo abajo con algo de confeti | 240, 110, 1440, 840 | 48, 360, 984, 1700 | `center top` |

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

## Escenas compuestas

Cada fondo es una ilustración compuesta alrededor del contenido, no un relleno al azar (`scenes_art.go` para las diez pantallas, `scenes_themes.go` para los temas, ayudas en `compose.go`):

- Un protagonista en un punto fuerte (una esquina o un tercio), de dos a cuatro motivos de apoyo y acentos pequeños, con una jerarquía de tamaños clara.
- Una línea de movimiento (estela punteada, cinta, guirnalda, luces o cadena) que enmarca el contenido y lleva la mirada del protagonista a los apoyos.
- Espacio negativo deliberado y asimetría: bordes enteros sin dibujo, y ningún motivo repetido junto a sí mismo.
- Dos o tres colores además de la tinta; en `hc` solo contornos tenues, sin rellenos.
- Una historia que encaja con la pantalla (por ejemplo, en `acceso` las cartas vuelan desde las coronas hasta casa).
- Ningún motivo de la capa cercana toca la zona segura.

Tests (`go test ./brand/tools/cmd/wallpapers`, necesitan `rsvg-convert`):

- La tinta de cualquier tesela de la zona segura no pasa del 8 %.
- Hay un solo protagonista: el motivo más grande mide al menos 52 px (×2,4 en móvil) y 1,3 veces el segundo, y no hay dos motivos medianos iguales pegados.
- Fuera de la zona segura hay al menos un 1 % de píxeles con tinta, y al menos un tercio de las teselas quedan vacías (espacio negativo).

## Fondos de tema (navidad y ocasiones)

Además de las diez pantallas, hay cinco temas, uno por conjunto (claro, oscuro, hc × escritorio, móvil), con la misma zona segura genérica y conservadora para que sirvan en cualquier pantalla: escritorio `220, 130, 1480, 820`, móvil `54, 400, 972, 1780`. Los tests y la hoja (`wallpapers-sheet.png`) los cubren igual que al resto.

| Tema | Qué es | Cuándo |
|---|---|---|
| `navidad` | Abeto con bolas (protagonista) en una esquina de abajo y una tira de luces por el borde de arriba; regalo, bastón, acebo y copos | Del 1 de diciembre al 6 de enero (día de Europe/Madrid), en todas las pantallas de la app |
| `cumpleanos` | Tarta con vela (protagonista) de la que suben globos; banderines arriba, regalo y confeti en racimos | Ocasión con «cumple»/«cumpleaños» en el nombre, o con un perfil asociado |
| `boda` | Una cinta cruza arriba hasta el lazo de la campana (protagonista); anillos, flores y corazones abajo | Ocasión con «boda» |
| `bebe` | Móvil de cuna con la luna (protagonista), estrella y nube; nubes y sonajero abajo | Ocasión con «bebé», «nacimiento» o «bautizo» |
| `amigo-invisible` | Sobres con interrogación viajan desde un regalo hasta la caja misteriosa (protagonista); interrogaciones sueltas | Ocasión con «amigo invisible» |
