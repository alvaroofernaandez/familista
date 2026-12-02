package email

import "time"

// Samples returns example data for every template, for previews.
func Samples() map[Kind]Data {
	const f = "https://familista.app/familia"
	return map[Kind]Data{
		KindWelcome:      Welcome{Name: "Lucía", CartaURL: f + "/carta"},
		KindFamilyInvite: FamilyInvite{InviterName: "Marta", FamilyName: "familia Ruiz", InviteURL: f + "/invitacion"},
		KindMemberJoined: MemberJoined{AdminName: "Marta", MemberName: "Pablo", FamilyName: "familia Ruiz", FamilyURL: f},
		KindReservationConfirmed: ReservationConfirmation{
			ReserverName: "Pablo", HolderName: "Lucía",
			Wish:      Wish{Title: "Zapatillas de running", Note: "Talla 38, color azul", Price: "49,90 €", StoreURL: "https://tienda.example/p"},
			FamilyURL: f,
		},
		KindReservedWishRemoved: ReservedWishRemoved{ReserverName: "Pablo", HolderName: "Lucía", WishTitle: "Zapatillas de running", FamilyURL: f},
		KindOccasionReminder:    OccasionReminder{Name: "Lucía", OccasionName: "Reyes Magos", OccasionDate: time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC), DaysLeft: 10, FamilyURL: f},
		KindSuggestionReceived:  SuggestionReceived{Name: "Lucía", SuggestionTitle: "Poder añadir fotos a los deseos"},
		KindSuggestionShipped:   SuggestionShipped{Name: "Lucía", SuggestionTitle: "Poder añadir fotos a los deseos", AppURL: "https://familista.app"},
		KindVerificationCode:    VerificationCode{Code: "482913", Minutes: 10},
		KindAccountDeleted:      AccountDeleted{Name: "Lucía"},
		KindMagicLink:           MagicLink{EntryURL: "https://familista.app/entrar/enlace?t=abc", Code: "482913", Minutes: 15},
	}
}
