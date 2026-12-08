package store

// The JSON shapes below are what the REST API returns; they match the frontend's store
// (web/src/lib/store.svelte.js), so field names are camelCase.

// Board is a kanban board, one per repository.
type Board struct {
	ID          int64   `json:"-"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Key         string  `json:"key"`
	NextNumber  int64   `json:"nextNumber"`
	CreatedAt   string  `json:"createdAt"`
	ArchivedAt  *string `json:"archivedAt"`
}

// Sprint is a named stage of a board. At most one per board is active.
type Sprint struct {
	ID        int64   `json:"id"`
	BoardID   int64   `json:"-"`
	Name      string  `json:"name"`
	Goal      string  `json:"goal"`
	StartsOn  *string `json:"startsOn"`
	EndsOn    *string `json:"endsOn"`
	Status    string  `json:"status"`
	StartedAt string  `json:"startedAt"`
	ClosedAt  *string `json:"closedAt"`
}

// Attention is the "agent is waiting for you in the CLI" flag.
type Attention struct {
	Message string `json:"message"`
	Since   string `json:"since"`
}

// Card is a task. Ref ("AK-12") is its public id.
type Card struct {
	ID          int64            `json:"-"`
	Ref         string           `json:"id"`
	BoardID     int64            `json:"-"`
	Board       string           `json:"board"`
	SprintID    *int64           `json:"sprint"`
	Number      int64            `json:"number"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	Position    float64          `json:"position"`
	CreatedBy   string           `json:"createdBy"`
	ReviewState string           `json:"reviewState"`
	ReviewRound int              `json:"reviewRound"`
	Attention   *Attention       `json:"attention"`
	CreatedAt   string           `json:"createdAt"`
	UpdatedAt   string           `json:"updatedAt"`
	StartedAt   *string          `json:"startedAt"`
	SubmittedAt *string          `json:"submittedAt"`
	FinishedAt  *string          `json:"finishedAt"`
	Checklist   []ChecklistItem  `json:"checklist"`
	Files       []Attachment     `json:"files"`
	Timeline    []*TimelineEntry `json:"timeline"`
	// Questions are threads outside the review, possible in any state.
	Questions []*Thread `json:"questions"`
	// OpenThreads counts unresolved review comments; OpenQuestions unresolved questions.
	OpenThreads   int `json:"openThreads"`
	OpenQuestions int `json:"openQuestions"`
}

// ChecklistItem is one step of a card's checklist.
type ChecklistItem struct {
	ID        int64   `json:"id"`
	CardID    int64   `json:"-"`
	Text      string  `json:"text"`
	Done      bool    `json:"done"`
	Position  float64 `json:"-"`
	UpdatedBy string  `json:"updatedBy"`
	UpdatedAt string  `json:"updatedAt"`
}

// Event is a change broadcast over SSE; its ID is the SSE event id.
type Event struct {
	ID        int64  `json:"id"`
	BoardID   *int64 `json:"-"`
	Board     string `json:"board,omitempty"`
	CardID    *int64 `json:"-"`
	Type      string `json:"type"`
	Actor     string `json:"actor"`
	Payload   string `json:"-"`
	CreatedAt string `json:"createdAt"`
}
