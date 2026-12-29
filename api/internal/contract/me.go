package contract

type MeOutput struct {
	Body Me
}

// Me is everything an app needs to draw for the signed-in user, saved on the phone.
type Me struct {
	User    MeUser          `json:"user"`
	Tenants []MeTenant      `json:"tenants" nullable:"false" doc:"Empty when the user belongs to no tenant"`
	Flags   map[string]bool `json:"flags" nullable:"false" doc:"The feature flags on for this user (rules on role and app); a store's own are on the store"`
	Shut    string          `json:"shut,omitempty" enum:"join,off,app" doc:"Why this app lets them in no further: join (in no tenant: show the join code), off (turned off), app (no level in this app); empty when in"`
}

type MeUser struct {
	ID        string `json:"id" format:"uuid"`
	Email     string `json:"email"`
	FullName  string `json:"fullName"`
	Role      string `json:"role" example:"USER"`
	AvatarURL string `json:"avatarUrl,omitempty"`
	Language  string `json:"language" example:"id" doc:"The profile's language; the app keeps a copy"`
	Phone     string `json:"phone,omitempty"`
	Since     string `json:"since,omitempty" format:"date-time" doc:"When the account was made"`
}

type MeTenant struct {
	ID           string    `json:"id" format:"uuid"`
	Slug         string    `json:"slug"`
	Name         string    `json:"name"`
	PayFrequency string    `json:"payFrequency" example:"bi_weekly"`
	Since        string    `json:"since,omitempty" format:"date" doc:"When the tenant began: no picker goes before it"`
	Access       MeAccess  `json:"access" doc:"The user's level in each app here; the screens hide what they cannot do"`
	PushOff      bool      `json:"pushOff,omitempty" doc:"An admin turned this app's notifications off for them here"`
	Owner        bool      `json:"owner" doc:"The tenant's owner: an admin everywhere, whatever the levels say"`
	Stores       []MeStore `json:"stores" nullable:"false" doc:"Seller: the stores the user is assigned to. Backoffice: every store of the tenant"`
}

type MeAccess struct {
	Seller     string `json:"seller" doc:"member, or '' for none"`
	Backoffice string `json:"backoffice" doc:"guest, member, admin, or '' for none"`
	Center     string `json:"center" required:"false" doc:"member, admin, or '' for none: Tea-Center"`
	Chat       string `json:"chat" required:"false" doc:"member, vip, admin, or '' for none: shown inside the other apps"`
	Tasks      string `json:"tasks" required:"false" doc:"Follows backoffice; only for apps from before 2026.12.18, ignored when saving"`
	Finance    string `json:"finance" required:"false" doc:"Follows backoffice; only for apps from before 2026.12.18, ignored when saving"`
}

type MeStore struct {
	ID        string          `json:"id" format:"uuid"`
	Name      string          `json:"name"`
	Status    string          `json:"status" example:"active"`
	OpenTime  string          `json:"openTime" example:"08:00"`
	CloseTime string          `json:"closeTime" example:"22:00"`
	IsDefault bool            `json:"isDefault" doc:"The store this user's app opens on"`
	Flags     map[string]bool `json:"flags" nullable:"false" doc:"The feature flags on at this store (rules on tenantId and storeId); a flag not listed is off"`
}

// MePatchInput changes the caller's own profile; what is left out stays as it is.
type MePatchInput struct {
	Body struct {
		Language string  `json:"language,omitempty" required:"false" enum:"en,id"`
		FullName *string `json:"fullName,omitempty" required:"false" maxLength:"200"`
		Phone    *string `json:"phone,omitempty" required:"false" maxLength:"30" doc:"Empty clears it"`
	}
}
