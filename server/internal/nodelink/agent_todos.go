package nodelink

const (
	LeaveForOwner       = "leave_for_owner"
	ListLeftForOwner    = "list_left_for_owner"
	ReplaceLeftForOwner = "replace_left_for_owner"
)

const (
	LeftQuestion = "question"
	LeftToTry    = "try"
	LeftToDo     = "do"
)

type LeftForOwner struct {
	Kind    string   `json:"kind" jsonschema:"question for something that you want to know, try for something to look at or test, do for something that only the owner can do"`
	Text    string   `json:"text" jsonschema:"one sentence of at most 300 characters, which makes sense without this conversation"`
	Choices []string `json:"choices,omitempty" jsonschema:"for a question: up to 6 short answers to choose from. The owner can always write another one"`
	GoesOn  bool     `json:"goes_on,omitempty" jsonschema:"for try and do: true when you go on with your work as soon as the owner did it, so you are told"`
}

type LeftChange struct {
	Entries []string `json:"entries" jsonschema:"the ids of the entries, as list_left_for_owner gives them"`
	Text    string   `json:"text,omitempty" jsonschema:"the one sentence that takes their place. Without it they are taken away"`
	Kind    string   `json:"kind,omitempty" jsonschema:"question, try or do. Without it, the kind of the entries"`
	Choices []string `json:"choices,omitempty" jsonschema:"the answers to choose from. Without them, a single entry keeps its own"`
	GoesOn  *bool    `json:"goes_on,omitempty" jsonschema:"as in leave_for_owner. Without it, a single entry keeps its own"`
}
