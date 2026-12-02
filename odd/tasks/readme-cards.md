# README feature cards

Goal: the "🎁 Y además" features get illustrated cards like "✨ Lo que trae",
drawn by brand/tools/cmd/readme (1200x800, blob + title + stickers/faces/icons).

- [x] RC-1 Add 8 cards to brand/tools/cmd/readme/main.go, reusing scene helpers and brand assets:
  card-deseos (enlace con vista previa, nota, precio, ilusión, orden; una carta por ocasión),
  card-amigo (amigo invisible en vivo: votos, sorteo animado),
  card-temas (Navidad, cumple, boda, bebé, amigo invisible),
  card-invitar (correo o enlace; entrar sin contraseña o con Google),
  card-avisos (correos 14 y 3 días antes, nuevo miembro, confirmación de reserva),
  card-perfil (foto, tallas, gustos; portada de familia),
  card-estilo (tema, color, letra, menos movimiento; se instala en el móvil),
  card-datos (cerrar sesión en todo, borrar cuenta; sugerencias).
  Regenerate, view every PNG, fix overlaps and clipped text.
- [x] RC-2 README: replace the "Y además" bullet list with a 2-column card table in the
  same markup as "Lo que trae"; every feature in the list keeps a caption. Alt text on each image.
