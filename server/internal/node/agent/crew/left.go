package crew

import "github.com/xicko/tsynapse/server/internal/nodelink"

const leftWords = "The owner reads on a phone what agents leave to them, in one short list. " +
	"When your work leaves something for the owner, put it there with leave_for_owner instead of a list at the end of your answer: a question that can wait, something to try, or something that only the owner can do. " +
	"One entry for each, and only what the owner really has to know or do. Decide small things yourself. " +
	"When you cannot go on without an answer, ask in the usual way instead. " +
	"Take away with replace_left_for_owner what is settled in the meantime. " +
	"An answer comes as your next message, with your sentence quoted."

const leftOfManager = "The entries of your workers are in the same list. When you hear of a worker, look at list_left_for_owner, then join, reword or take away entries, so that the owner finds a few clear ones."

var leftTools = []tool{
	acting[nodelink.LeftForOwner](nodelink.LeaveForOwner, "Leave something for the owner", "Puts one entry into the list of what is left for the owner: a question that can wait, something to try, or something that only the owner can do. It does not ring. You go on without waiting."),
	looking[nothing](nodelink.ListLeftForOwner, "List what is left for the owner", "Lists your open entries, and what the owner answered or did within the last day. A manager sees those of the whole project."),
	ending[nodelink.LeftChange](nodelink.ReplaceLeftForOwner, "Replace what is left for the owner", "Puts one sentence in place of one or several open entries, or takes them away. A manager can do that with every entry of the project."),
}
