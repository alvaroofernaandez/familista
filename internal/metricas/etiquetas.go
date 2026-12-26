package metricas

import "strings"

// Spanish labels for the admin resumen. They are optional in the contract (the
// panel humanises what has none) and never change a number.

var etiquetasRuntime = map[string]string{
	"memoriaMB":       "Memoria en uso (MB)",
	"goroutines":      "Tareas en marcha",
	"streamsAbiertos": "Conexiones en directo abiertas",
}

var etiquetasTablas = map[string]string{
	"amigo_cierres":              "Amigo invisible: votaciones cerradas",
	"amigo_opciones":             "Amigo invisible: opciones",
	"amigo_parejas":              "Amigo invisible: parejas sorteadas",
	"amigo_participantes":        "Amigo invisible: participantes",
	"amigo_sorteos":              "Amigo invisible: sorteos",
	"amigo_votos":                "Amigo invisible: votos",
	"cuentas":                    "Cuentas",
	"deseo_imagenes":             "Imágenes de deseos",
	"deseo_imagenes_sin_familia": "Imágenes de deseos sin familia",
	"deseos":                     "Deseos",
	"deseos_sin_familia":         "Deseos sin familia",
	"eventos":                    "Eventos registrados",
	"familias":                   "Familias",
	"fotos":                      "Fotos",
	"invitaciones":               "Invitaciones",
	"login_tokens":               "Enlaces de entrada",
	"metricas_clave":             "Clave de las métricas",
	"miembros":                   "Miembros de familias",
	"ocasiones":                  "Ocasiones",
	"perfiles":                   "Personas",
	"preferencias":               "Preferencias",
	"recordatorios_enviados":     "Recordatorios enviados",
	"reservas":                   "Reservas",
	"reservas_sin_familia":       "Reservas sin familia",
	"schema_migrations":          "Versiones de la base de datos",
	"sesiones":                   "Sesiones abiertas",
	"sugerencias":                "Sugerencias",
}

// etiquetaTabla labels a table; one added later without a label reads as its
// own name in words ("nueva_tabla" -> "Nueva tabla").
func etiquetaTabla(name string) string {
	if l, ok := etiquetasTablas[name]; ok {
		return l
	}
	words := strings.ReplaceAll(name, "_", " ")
	return strings.ToUpper(words[:1]) + words[1:]
}

// etiquetasRutas name the main API routes by what the person is doing.
var etiquetasRutas = map[string]string{
	"POST /api/auth/email":                                          "Pedir el enlace de entrada",
	"POST /api/auth/link":                                           "Entrar con el enlace",
	"POST /api/auth/code":                                           "Entrar con el código",
	"POST /api/auth/signout":                                        "Cerrar sesión",
	"POST /api/auth/signout-all":                                    "Cerrar sesión en todos los dispositivos",
	"GET /api/me":                                                   "Ver mi cuenta",
	"DELETE /api/me":                                                "Borrar mi cuenta",
	"GET /api/me/preferences":                                       "Ver mis preferencias",
	"PUT /api/me/preferences":                                       "Guardar mis preferencias",
	"GET /api/familias":                                             "Ver mis familias",
	"POST /api/familias":                                            "Crear una familia",
	"GET /api/familias/{id}":                                        "Ver una familia",
	"PATCH /api/familias/{id}":                                      "Cambiar el nombre de la familia",
	"POST /api/familias/{id}/salir":                                 "Salir de una familia",
	"POST /api/familias/{id}/invitacion":                            "Crear un enlace de invitación",
	"DELETE /api/familias/{id}/invitacion":                          "Anular el enlace de invitación",
	"POST /api/familias/{id}/invitacion/correo":                     "Invitar por correo",
	"GET /api/invitaciones/{code}":                                  "Abrir una invitación",
	"POST /api/invitaciones/{code}/unirse":                          "Unirse a una familia",
	"POST /api/familias/{id}/perfiles":                              "Añadir a alguien sin cuenta",
	"PATCH /api/familias/{id}/miembros/{perfil}":                    "Cambiar el papel de un miembro",
	"DELETE /api/familias/{id}/miembros/{perfil}":                   "Quitar a un miembro",
	"PUT /api/familias/{id}/portada":                                "Poner la portada de la familia",
	"DELETE /api/familias/{id}/portada":                             "Quitar la portada de la familia",
	"GET /api/familias/{id}/ocasiones":                              "Ver las ocasiones",
	"POST /api/familias/{id}/ocasiones":                             "Crear una ocasión",
	"GET /api/familias/{id}/ocasiones/{oid}":                        "Ver una ocasión",
	"PATCH /api/familias/{id}/ocasiones/{oid}":                      "Editar una ocasión",
	"DELETE /api/familias/{id}/ocasiones/{oid}":                     "Borrar una ocasión",
	"GET /api/perfiles":                                             "Ver mis perfiles",
	"POST /api/perfiles":                                            "Crear un perfil",
	"PATCH /api/perfiles/{perfil}":                                  "Editar un perfil",
	"DELETE /api/perfiles/{perfil}":                                 "Borrar un perfil",
	"GET /api/perfiles/{perfil}/perfil":                             "Ver el perfil de una persona",
	"GET /api/perfiles/{perfil}/cartas":                             "Ver las cartas de una persona",
	"PUT /api/perfiles/{perfil}/perfil":                             "Guardar el perfil de una persona",
	"PUT /api/perfiles/{perfil}/foto":                               "Cambiar la foto de perfil",
	"POST /api/fotos":                                               "Subir una foto",
	"GET /api/fotos/{id}":                                           "Ver una foto",
	"GET /api/ocasiones/{ocasion}/perfiles/{perfil}/carta":          "Ver una carta",
	"POST /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos":        "Añadir un deseo",
	"POST /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos/copiar": "Copiar deseos de otra carta",
	"PUT /api/ocasiones/{ocasion}/perfiles/{perfil}/deseos/orden":   "Ordenar los deseos",
	"GET /api/ocasiones/{ocasion}/perfiles/{perfil}/reservas":       "Ver las reservas de una carta",
	"GET /api/ocasiones/{ocasion}/reservas":                         "Ver qué queda por regalar en una ocasión",
	"POST /api/enlaces/vista":                                       "Leer el enlace de una tienda",
	"PATCH /api/deseos/{id}":                                        "Editar un deseo",
	"DELETE /api/deseos/{id}":                                       "Quitar un deseo",
	"GET /api/deseos/{id}/imagen":                                   "Ver la imagen de un deseo",
	"POST /api/deseos/{id}/reserva":                                 "Reservar un regalo",
	"DELETE /api/deseos/{id}/reserva":                               "Quitar una reserva",
	"GET /api/ocasiones/{oid}/amigo":                                "Ver el amigo invisible",
	"GET /api/ocasiones/{oid}/directo":                              "Seguir una ocasión en directo",
	"POST /api/ocasiones/{oid}/amigo/sorteo":                        "Sortear el amigo invisible",
	"POST /api/ocasiones/{oid}/amigo/opciones":                      "Proponer una opción del amigo invisible",
	"POST /api/ocasiones/{oid}/amigo/cerrar":                        "Cerrar la votación",
	"PUT /api/ocasiones/{oid}/amigo/votos":                          "Votar en el amigo invisible",
	"PUT /api/ocasiones/{oid}/amigo/participantes/{pid}":            "Apuntar a alguien al amigo invisible",
	"DELETE /api/ocasiones/{oid}/amigo/participantes/{pid}":         "Quitar a alguien del amigo invisible",
	"GET /api/sugerencias":                                          "Ver mis sugerencias",
	"POST /api/sugerencias":                                         "Enviar una sugerencia",
	"GET /api/auth/config":                                          "Cargar la configuración de entrada",
	"GET /health":                                                   "Comprobar que la app responde",
}
