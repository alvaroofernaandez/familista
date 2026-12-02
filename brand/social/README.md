# Imágenes para compartir

Tarjetas de vista previa (Open Graph), formatos de lanzamiento y maquetas de la portada. Generadas por
`go run ./brand/tools/cmd/social` (desde la raíz del repo). No editar los SVG a mano. El banner del README
no está aquí: es `docs/readme/hero`, de `cmd/readme`.

| Archivo | Tamaño | Uso |
|---|---|---|
| `og-default` | 1200 × 630 | Vista previa por defecto de cualquier página |
| `og-invitacion` | 1200 × 630 | Ejemplo de «Te han invitado a la familia Ruiz» |
| `og-invitacion-plantilla` | 1200 × 630 | Igual, con el nombre «Nombre» para sustituir |
| `og-carta` | 1200 × 630 | Ejemplo de «La carta de Lucía» |
| `og-carta-plantilla` | 1200 × 630 | Igual, con el nombre «Nombre» para sustituir |
| `lanzamiento-1080x1080` | 1080 × 1080 | Publicación cuadrada |
| `lanzamiento-1080x1920` | 1080 × 1920 | Historia o vídeo vertical (fondo noche) |
| `lanzamiento-1600x900` | 1600 × 900 | Cabecera o presentación horizontal |
| `landing-escritorio` | 1440 × 900 | Maqueta de la portada en ordenador |
| `landing-movil` | 390 × 844 (PNG a 2×) | Maqueta de la portada en móvil |

Cada imagen existe en `.svg` y `.png` (menos de 300 KB).

## Reglas

1. Usa los archivos tal cual: no recortes, no cambies colores ni tipografía, no añadas texto encima.
2. Para invitaciones y cartas, parte de la plantilla. En su SVG el nombre es el texto con `id="nombre"`: cámbialo
   y vuelve a generar el PNG. Los nombres largos se encogen solos hasta unos 560 px; si no caben, acórtalos.
3. Vista previa de una carta: nunca muestra deseos reales, reservas ni quién ha reservado. El ejemplo solo
   enseña una carta de muestra.
4. Un solo mensaje por imagen. Textos en español de España, tuteando, sin tecnicismos ni enlaces como texto.
5. Mínimo en pantalla: 1200 × 630 para vistas previas. En redes, respeta un margen de seguridad de 60 px.
6. Fondo claro por defecto; el fondo noche (`theme.dark.bg` de los tokens) solo en invitación e historia vertical.
7. Las maquetas de portada son guía de diseño, no la portada final: la maquetación real vive en la web.
