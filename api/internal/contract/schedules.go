package contract

// Schedule is something the worker does by itself at a time (task 173).
type Schedule struct {
	ID     string `json:"id" enum:"day_summary,pay_total,supply_warning,supply_low,supply_reminder,balance_reminder,push_reminder,weather,cleanup,developer,release,backup"`
	System bool   `json:"system" doc:"The app's own, the same for every business: nobody changes it"`
	On     bool   `json:"on"`
	From   string `json:"from" doc:"When it runs, WIB: 08:00"`
	Until  string `json:"until" doc:"Its last time of the day; once a day, the same as from"`
	Every  int    `json:"every" doc:"Minutes between two of a day; 0 is once a day"`
	Days   []int  `json:"days" nullable:"false" doc:"The days it runs on, 0 is Sunday; none is every day"`
	// Earliest and Latest: a business moves a message only within them.
	Earliest string       `json:"earliest,omitempty" doc:"It can be moved from here; only a message"`
	Latest   string       `json:"latest,omitempty" doc:"It can be moved up to here; only a message"`
	Next     string       `json:"next,omitempty" format:"date-time" doc:"When it runs next; none while off"`
	Last     *ScheduleRun `json:"last,omitempty" doc:"Its newest run, of the last 30 days"`
}

// ScheduleRun is one time it ran.
type ScheduleRun struct {
	ID    string   `json:"id"`
	At    string   `json:"at" format:"date-time"`
	State string   `json:"state" enum:"ok,failed,running"`
	Ms    *int     `json:"ms,omitempty" doc:"How long it took"`
	Sent  int      `json:"sent" doc:"How many messages it sent"`
	Names []string `json:"names" nullable:"false" doc:"What they were about: items, stores, people"`
}

type SchedulesOutput struct {
	Body struct {
		Schedules []Schedule `json:"schedules" nullable:"false"`
		Triggers  []Trigger  `json:"triggers" nullable:"false"`
	}
}

// Trigger is a message something that happens sends; nobody changes it.
type Trigger struct {
	ID   string `json:"id" enum:"payout_paid,day_fixed,weather_line,dev_join"`
	Last string `json:"last,omitempty" format:"date-time" doc:"When it was last sent"`
}

type ScheduleInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" maxLength:"40"`
}

type ScheduleOutput struct {
	Body struct {
		Schedule
		Runs []ScheduleRun `json:"runs" nullable:"false" doc:"The newest 50, of the last 30 days"`
	}
}

type UpdateScheduleInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" maxLength:"40"`
	Body   ScheduleChange
}

// ScheduleChange is a message's switch and times, all of them.
type ScheduleChange struct {
	On    bool   `json:"on"`
	From  string `json:"from" pattern:"^([01][0-9]|2[0-3]):(00|30)$"`
	Until string `json:"until" pattern:"^([01][0-9]|2[0-3]):(00|30)$" doc:"Read only for one that runs through the day"`
	Every int    `json:"every" minimum:"0" maximum:"720" doc:"Minutes, whole hours; read only for one that runs through the day"`
}
