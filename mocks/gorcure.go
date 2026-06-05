package mocks

import "github.com/eddyjj92/gorcure/contracts"

// Gorcure is a test double recording every published update. It satisfies
// contracts.Gorcure so it can replace the real publisher in tests.
type Gorcure struct {
	// Updates holds every update passed to Publish/PublishUpdate, in order.
	Updates []contracts.Update
	// ID is the fake event id returned by every call.
	ID string
	// Err, when set, is returned by every call without recording the update.
	Err error
}

// New returns an empty mock publisher.
func New() *Gorcure {
	return &Gorcure{ID: "mock-event-id"}
}

// Publish records a single-topic update.
func (m *Gorcure) Publish(topic string, data any) (string, error) {
	str, ok := data.(string)
	if !ok {
		str = ""
	}

	return m.PublishUpdate(contracts.Update{Topics: []string{topic}, Data: str})
}

// PublishUpdate records the update (unless Err is set) and returns the fake id.
func (m *Gorcure) PublishUpdate(update contracts.Update) (string, error) {
	if m.Err != nil {
		return "", m.Err
	}

	m.Updates = append(m.Updates, update)

	return m.ID, nil
}

// Count returns how many updates were recorded.
func (m *Gorcure) Count() int { return len(m.Updates) }

// Last returns the most recently recorded update and whether one exists.
func (m *Gorcure) Last() (contracts.Update, bool) {
	if len(m.Updates) == 0 {
		return contracts.Update{}, false
	}

	return m.Updates[len(m.Updates)-1], true
}
