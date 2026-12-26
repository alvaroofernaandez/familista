# Componentes de Familista

CSS: `web/static/css/components.css`, después de `tokens.css`. Solo variables de `tokens.css`: sin colores ni duraciones sueltas. Se adapta solo a los ejes de personalización del `<html>`: `data-theme`, `data-accent`, `data-text-size`, `data-density`, `data-font`, `data-headings`, `data-motion`, `data-contrast`.

Muestra: `index.html` (autocontenida: CSS, iconos, fuentes, fondos e ilustraciones dentro). Se genera desde `index.src.html` con `go run ./brand/components/build` desde la raíz. Parámetros de prueba: `index.html?theme=dark&contrast=more&accent=lacre&text-size=xl&font=easy&headings=plain&density=compact&motion=reduce`.

## Reglas generales

- Objetivo táctil mínimo de 44 px. La densidad compacta solo baja a 40 px con ratón (`--tap`).
- Foco visible siempre (`:focus-visible` de tokens). Nunca `outline: none`.
- Iconos solo del sprite, con `aria-hidden`; un botón solo de icono lleva `aria-label` en español.
- Gluten solo en títulos de pantalla (28 px o más). Todo lo demás, fuente del cuerpo.
- Textos en español neutro, glosario del manual. Nada técnico a la vista.

## Por componente

| Componente | Uso |
|---|---|
| `.btn` | Un principal por pantalla. Variantes `--secondary`, `--ghost`, `--danger`, `--icon`, `--block`. Cargando: `aria-busy="true"`. Desactivado: `disabled`. |
| `.field` + `.input` `.select` `.textarea` | Etiqueta siempre visible. Error con `aria-invalid="true"` y `.field__error` (icono y frase, nunca solo color). `.select` va dentro de `.select-wrap`. |
| `.date-field` | Botón que abre nuestro calendario en una hoja. Nunca el selector de fecha del navegador. |
| `.kinds` + `.kind` | Elegir entre pocas opciones, cada una con su icono y todas a la vista. |
| `.input--code` | Código de seis cifras del correo: grande, centrado y pegable con espacios. |
| `.check`, `.switch`, `.segmented`, `.swatches` | Casillas, interruptores (`role="switch"`), opciones en grupo y colores. La etiqueta entera es el objetivo táctil. |
| `.card` | Variantes `--accent`, `--sunken`, `--flat`, `--link`. Sobre fondos decorativos, siempre opaca. |
| `.tile` | Una ocasión, una persona o una carta en una lista: algo que se reconoce de un vistazo, nombre, una línea de datos y un estado. `--next` (lo próximo), `--mine`, `--quiet` (vacía), `--add`. En una lista, todas del alto de la mayor y el nombre en dos líneas como mucho. |
| `.leaf` | Hoja de calendario de una ocasión, en su color (`data-hue`). Decorativa (`aria-hidden`): la fecha va siempre escrita al lado. `--sm`, `--lg`. |
| `.hero` | Cabecera de una ocasión, una carta o una persona (`--person`, `--carta`), en su color (`data-hue`). |
| `.more` + `.menu` | Botón «Más opciones» y su menú (`popover`): editar, borrar y lo que se usa de vez en cuando. |
| `.size`, `.likes` | Tallas y gustos en el perfil de una persona; `.sizes--facts` para otros datos (lo acordado en el sorteo). |
| `.blocks` + `.block` | Mi perfil: un bloque por tema con su lápiz (`.block__edit`), que abre una hoja con solo eso. |
| `.wish` | Un deseo, siempre del mismo alto: foto, título en dos líneas, precio o «Sin precio», una línea de nota y pie. Entero se lee al tocarlo (`.wish__open`). Quien tiene la carta: sin `data-reservation`, `.wish__tag` ni `.wish__reservation`, jamás. Familia: `data-reservation="free"` (botón Reservar), `"mine"` («Lo regalas» + Cancelar), `"other"` («Reservado», sin nombre). |
| `.tally` | Filtros con su número: Todos, Libres, Mis reservas. |
| `.faces` + `.face` | Las caras de la familia en una fila que se desliza; `--add` para invitar; `.face__sub` para «Aquí» (guarda su sitio vacía). |
| `.looks` + `.look` | Elegir viendo el resultado: tema, tamaño, letra, espacio. |
| `.avatar` | Con cuenta: borde continuo. Perfil gestionado: `--managed` (discontinuo) y siempre «(lo gestionas tú)» en el texto. Tonos `data-tone` 2 a 4. |
| `.badge`, `.chip` | Badge informa; chip filtra (`aria-pressed`). |
| `.link-card` | Vista previa de enlace: normal, `--loading`, `--error`. Nunca la dirección como etiqueta: «Ver en la tienda». |
| `.toast` | Dentro de `.toast-region`. `role="status"`; `role="alert"` solo en errores. Una frase corta. |
| `.dialog` | `<dialog>` modal. Título como pregunta, botón de acción con el verbo exacto. En móvil sale desde abajo. |
| `.sheet` | Hoja desde abajo: tirador, cabecera con cerrar y contenido. En pantallas bajas se desplaza por dentro y la cabecera se queda. |
| `.topbar`, `.tabbar`, `.sidebar`, `.app-shell` | Barra inferior en móvil, lateral desde 48 rem. Página actual con `aria-current="page"` y `.tabbar__mark` dentro. El título lleva debajo una línea de contexto (`.topbar__sub`). |
| `.empty` | Dibujo animado (`.scene`, de `web/src/scenes`), título, frase y un botón. Uno por pantalla. |
| `.loading` + `.skeleton` | La silueta de lo que viene, con las mismas cajas, para que nada se mueva al llegar. Aparece con un pequeño retraso: una respuesta rápida no enseña barras. |
| `.wallpaper` | Fondo decorativo con `--wallpaper` y `--wallpaper-pos`. Contenido en la zona segura, en tarjetas opacas. Sin fondo en oscuro con contraste alto. |

## Movimiento

- Duraciones y curvas solo de `tokens.css` (`--dur-*`, `--ease-*`).
- Todo se detiene con `data-motion="reduce"` y con `prefers-reduced-motion`; el estado final se ve igual.
- Lo que hace la persona se ve al momento y se deshace solo, con un aviso, si no se pudo guardar.
- Lo que cambia de sitio se desliza hasta él (`flip()` en `web/src/scripts/flip.ts`); nada salta.

## Privacidad de reservas

Las pantallas de quien tiene la carta no incluyen la palabra «reservar», conteos, insignias ni iconos `reservar`, `reservado` o `sorpresa`. La vista de la familia es otra plantilla, no la misma con elementos ocultos.
