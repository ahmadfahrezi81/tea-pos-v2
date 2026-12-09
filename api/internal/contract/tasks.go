package contract

// Task is a task as made: for a person, a store, or every store.
type Task struct {
	ID             string `json:"id" format:"uuid"`
	Title          string `json:"title"`
	Details        string `json:"details,omitempty"`
	AssigneeID     string `json:"assigneeId,omitempty" format:"uuid" doc:"Set: a person's task"`
	AssigneeName   string `json:"assigneeName,omitempty"`
	AssigneeAvatar string `json:"assigneeAvatar,omitempty"`
	StoreID        string `json:"storeId,omitempty" format:"uuid" doc:"A store's task: anyone on shift there"`
	StoreName      string `json:"storeName,omitempty"`
	EveryStore     bool   `json:"everyStore" doc:"On every open store's list, not demo or closed ones"`
	At             string `json:"at,omitempty" example:"07:00"`
	Repeat         string `json:"repeat" enum:"none,daily,weekly" doc:"none: once"`
	Weekdays       int    `json:"weekdays" doc:"Weekly: a bit per day, Monday 1 to Sunday 64"`
	StartsOn       string `json:"startsOn" format:"date" doc:"A one-off's day, or the first day a repeat is due"`
}

// DueTask is a task on one day's list; a store's task once per store, with storeId that store.
type DueTask struct {
	Task
	Tick *TaskTick `json:"tick,omitempty" doc:"Ticked that day"`
}

type TaskTick struct {
	ID     string `json:"id" format:"uuid"`
	DoneAt string `json:"doneAt" format:"date-time"`
	DoneBy string `json:"doneBy"`
}

type DueTasksInput struct {
	Tenant string `path:"tenant"`
	View   string `query:"view" enum:"mine,everyone" default:"mine" doc:"mine: mine and my stores'; everyone: the backoffice only"`
	Date   string `query:"date" format:"date" doc:"Today (WIB) when left out"`
}

type TaskDaysInput struct {
	Tenant string `path:"tenant"`
	From   string `query:"from" format:"date" required:"true"`
	To     string `query:"to" format:"date" required:"true" doc:"At most 62 days after from"`
}

// TaskDay is one day of the calendar: people's tasks due and done; days without any are left out.
type TaskDay struct {
	Date string `json:"date" format:"date"`
	Due  int    `json:"due"`
	Done int    `json:"done"`
}

type TaskDaysOutput struct {
	Body struct {
		Days []TaskDay `json:"days"`
	}
}

type DueTasksOutput struct {
	Body struct {
		Date  string    `json:"date" format:"date"`
		Tasks []DueTask `json:"tasks" nullable:"false" doc:"By time, then title, then store"`
	}
}

type TasksOutput struct {
	Body struct {
		Tasks []Task `json:"tasks" nullable:"false" doc:"By title"`
	}
}

// TaskChange is a task's fields, set at once: a new task or an edit.
type TaskChange struct {
	Title      string `json:"title" minLength:"1" maxLength:"120"`
	Details    string `json:"details,omitempty" maxLength:"1000"`
	AssigneeID string `json:"assigneeId,omitempty" format:"uuid" doc:"A person; leave out for a store's task"`
	StoreID    string `json:"storeId,omitempty" format:"uuid" doc:"A store; leave out for a person's task"`
	EveryStore bool   `json:"everyStore,omitempty" doc:"No person, no store: on every open store's list, not demo or closed ones"`
	At         string `json:"at,omitempty" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" example:"07:00"`
	Repeat     string `json:"repeat" enum:"none,daily,weekly"`
	Weekdays   int    `json:"weekdays,omitempty" minimum:"0" maximum:"127" doc:"Weekly only, at least one day"`
	StartsOn   string `json:"startsOn" format:"date"`
}

type CreateTaskInput struct {
	Tenant string `path:"tenant"`
	Body   TaskChange
}

type UpdateTaskInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   TaskChange
}

type TaskInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type TaskOutput struct {
	Body Task
}

type TickTaskInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		StoreID string `json:"storeId,omitempty" format:"uuid" doc:"A store's task: which store's list"`
	}
}

type TickTaskOutput struct {
	Body struct {
		ID string `json:"id" format:"uuid"`
	}
}

type UntickTaskInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Tick   string `path:"tick" format:"uuid"`
}
