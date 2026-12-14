package domain

type TicketPriority string

const (
	TicketPriorityHigh   TicketPriority = "high"
	TicketPriorityLow    TicketPriority = "low"
	TicketPriorityNormal TicketPriority = "normal"
)

func (t TicketPriority) IsValid() bool {
	switch t {
	case TicketPriorityHigh, TicketPriorityLow, TicketPriorityNormal:
		return true
	default:
		return false
	}
}
