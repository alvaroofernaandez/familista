// Package email renders the transactional emails of Familista.
//
// Every email has a typed data struct. Emails addressed to the holder of a
// carta (see HolderFacing) use structs that have no reservation fields at all,
// so reservation data cannot reach them by construction.
package email

import "time"

// Kind identifies one email template.
type Kind string

const (
	KindWelcome              Kind = "welcome"
	KindFamilyInvite         Kind = "family_invite"
	KindMemberJoined         Kind = "member_joined"
	KindReservationConfirmed Kind = "reservation_confirmation"
	KindReservedWishRemoved  Kind = "reserved_wish_removed"
	KindOccasionReminder     Kind = "occasion_reminder"
	KindSuggestionReceived   Kind = "suggestion_received"
	KindSuggestionShipped    Kind = "suggestion_shipped"
	KindVerificationCode     Kind = "verification_code"
	KindMagicLink            Kind = "magic_link"
	KindAccountDeleted       Kind = "account_deleted"
)

// Message is a fully rendered email.
type Message struct {
	Subject string
	Preview string
	HTML    string
	Text    string
}

// Data is implemented by every template data struct.
type Data interface {
	Kind() Kind
}

// Wish is the public description of one deseo, shown on the wish card.
type Wish struct {
	Title    string
	Note     string
	Price    string // already formatted, e.g. "12,50 €"
	StoreURL string // optional
}

// Welcome is sent to a person who just created an account.
type Welcome struct {
	Name     string
	CartaURL string
}

// FamilyInvite is sent to a person invited to a familia.
type FamilyInvite struct {
	InviterName string
	FamilyName  string
	InviteURL   string
}

// MemberJoined is sent to the administrators when someone joins the familia.
type MemberJoined struct {
	AdminName  string
	MemberName string
	FamilyName string
	FamilyURL  string
}

// ReservationConfirmation is sent to the person who reserved a wish.
// It is never sent to the holder of the carta.
type ReservationConfirmation struct {
	ReserverName string
	HolderName   string
	Wish         Wish
	FamilyURL    string
}

// ReservedWishRemoved tells the reserver that the holder removed a wish they
// had reserved. It is never sent to the holder of the carta.
type ReservedWishRemoved struct {
	ReserverName string
	HolderName   string
	WishTitle    string
	FamilyURL    string
}

// OccasionReminder is a friendly nudge before an ocasión.
type OccasionReminder struct {
	Name         string
	OccasionName string
	OccasionDate time.Time
	DaysLeft     int
	FamilyURL    string
}

// SuggestionReceived confirms that a sugerencia to Familista arrived.
type SuggestionReceived struct {
	Name            string
	SuggestionTitle string
}

// SuggestionShipped tells the author that their sugerencia is now in Familista.
type SuggestionShipped struct {
	Name            string
	SuggestionTitle string
	AppURL          string
}

// AccountDeleted says goodbye to a person whose account was just deleted.
type AccountDeleted struct {
	Name string
}

// VerificationCode carries the code to confirm an email address.
type VerificationCode struct {
	Code    string
	Minutes int
}

// MagicLink carries the enlace to enter without a password.
type MagicLink struct {
	EntryURL string
	Code     string // optional 6-digit fallback, to enter on another device
	Minutes  int
}

func (Welcome) Kind() Kind                 { return KindWelcome }
func (FamilyInvite) Kind() Kind            { return KindFamilyInvite }
func (MemberJoined) Kind() Kind            { return KindMemberJoined }
func (ReservationConfirmation) Kind() Kind { return KindReservationConfirmed }
func (ReservedWishRemoved) Kind() Kind     { return KindReservedWishRemoved }
func (OccasionReminder) Kind() Kind        { return KindOccasionReminder }
func (SuggestionReceived) Kind() Kind      { return KindSuggestionReceived }
func (SuggestionShipped) Kind() Kind       { return KindSuggestionShipped }
func (VerificationCode) Kind() Kind        { return KindVerificationCode }
func (MagicLink) Kind() Kind               { return KindMagicLink }
func (AccountDeleted) Kind() Kind          { return KindAccountDeleted }

// Kinds lists every template.
func Kinds() []Kind {
	return []Kind{
		KindWelcome, KindFamilyInvite, KindMemberJoined, KindReservationConfirmed,
		KindReservedWishRemoved, KindOccasionReminder, KindSuggestionReceived,
		KindSuggestionShipped, KindVerificationCode, KindMagicLink, KindAccountDeleted,
	}
}

// HolderFacing reports whether the email may be addressed to the holder of a
// carta. Only the two reserver emails are not: all others must stay free of
// reservation data.
func HolderFacing(k Kind) bool {
	return k != KindReservationConfirmed && k != KindReservedWishRemoved
}
