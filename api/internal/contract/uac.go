package contract

import "time"

type UacOutput struct {
	Body struct {
		People []UacPerson `json:"people" nullable:"false" doc:"Active first, then by name"`
	}
}

type UacPerson struct {
	ID        string   `json:"id" format:"uuid"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	AvatarURL string   `json:"avatarUrl,omitempty"`
	Phone     string   `json:"phone,omitempty"`
	Since     string   `json:"since,omitempty" format:"date-time" doc:"When the account was made"`
	Active    bool     `json:"active"`
	Owner     bool     `json:"owner"`
	Access    MeAccess `json:"access"`
	StoreIDs  []string `json:"storeIds" nullable:"false"`
	// What the People list shows at a glance; set under Pay.
	CommissionTypeID string    `json:"commissionTypeId,omitempty" format:"uuid"`
	CommissionName   string    `json:"commissionName,omitempty"`
	CommissionRate   int64     `json:"commissionRate" doc:"Rupiah per cup; 0 without a type"`
	ClaimTypeIDs     []string  `json:"claimTypeIds" nullable:"false" doc:"Enabled claim types they may claim"`
	Bank             *Bank     `json:"bank,omitempty" doc:"Only when reading one person; set by them in the seller app"`
	Push             []UacPush `json:"push,omitempty" doc:"Notifications in each app they may use; only for an admin reading one person with chat"`
}

// UacPush is a person's notifications in one app: a phone rings only when both On and not Off.
type UacPush struct {
	App    string     `json:"app" enum:"seller,backoffice,center"`
	On     bool       `json:"on" doc:"Their phone has them on"`
	Off    bool       `json:"off" doc:"An admin turned them off"`
	SeenAt *time.Time `json:"seenAt,omitempty" doc:"When that phone last opened the app"`
}

type UacPersonInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
}

type UacPersonOutput struct {
	Body UacPerson
}

// UacPersonChange is everything about one person, set in one transaction: nobody half set up.
type UacPersonChange struct {
	Access   MeAccess `json:"access" doc:"Each app's level, or '' for none; only the levels each app offers"`
	StoreIDs []string `json:"storeIds" nullable:"false" maxItems:"100" doc:"Exactly these of the tenant's stores"`
	Active   bool     `json:"active"`
}

type SetUacPersonInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
	Body   UacPersonChange
}

type SetUacPushInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
	App    string `path:"app" enum:"seller,backoffice,center"`
	Body   struct {
		Off bool `json:"off"`
	}
}

type UacLogoutInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
}

type UacSessionsOutput struct {
	Body struct {
		Sessions []UacSession `json:"sessions" nullable:"false" doc:"Still running, the latest used first"`
	}
}

// UacSession is one phone or computer a person is signed in on, in one app.
type UacSession struct {
	ID         string    `json:"id" format:"uuid"`
	App        string    `json:"app" enum:"seller,backoffice"`
	Device     string    `json:"device,omitempty" doc:"Read from the user agent, for example iPhone · Safari; empty when unknown"`
	UserAgent  string    `json:"userAgent,omitempty"`
	IP         string    `json:"ip,omitempty"`
	SignedInAt time.Time `json:"signedInAt"`
	LastSeenAt time.Time `json:"lastSeenAt" doc:"Moved at most once a day, as the session renews"`
	Current    bool      `json:"current" doc:"The caller's own session"`
}

type EndUacSessionInput struct {
	Tenant    string `path:"tenant"`
	UserID    string `path:"userId" format:"uuid"`
	SessionID string `path:"sessionId" format:"uuid"`
}

// SetUacDetailsInput is what an admin may change of what a person sets for themselves.
type SetUacDetailsInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
	Body   struct {
		FullName string `json:"fullName" maxLength:"200"`
		Phone    string `json:"phone" maxLength:"30" doc:"Empty clears it"`
	}
}

// JoinCode is what someone in no business shows the owner (task 111).
type JoinCode struct {
	Code  string    `json:"code" pattern:"^[0-9]{6}$" doc:"Six numbers"`
	Until time.Time `json:"until" doc:"After this the page asks for a new one"`
}

type JoinCodeOutput struct {
	Body JoinCode
}

type FindJoinCodeInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Code string `json:"code" pattern:"^[0-9]{6}$"`
	}
}

// JoinPerson is who is showing a code: enough to know it is the right person.
type JoinPerson struct {
	ID        string `json:"id" format:"uuid"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatarUrl,omitempty"`
}

type JoinPersonOutput struct {
	Body JoinPerson
}

// AddUacPersonInput lets the person showing the code in with these levels and stores, in one transaction.
type AddUacPersonInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Code string `json:"code" pattern:"^[0-9]{6}$"`
		UacPersonChange
	}
}
