package manager

import (
	"fmt"
	"strings"

	"github.com/RaSan147/keyboardsounds-prime/backend/listener/listenertypes"
	"github.com/RaSan147/keyboardsounds-prime/backend/profile"
	"github.com/samber/lo"
)

// pickMouseSourceID resolves which profile source ID to use for this button:
// Other buttons (last match wins) → Default → Sources list.
func (m *Manager) pickMouseSourceID(p *profile.Profile, event listenertypes.ButtonEvent, persistentRandom bool, seed uint64) (string, error) {
	scope := fmt.Sprintf(
		"mouse-source:%s:%s",
		p.Details.Name,
		strings.ToLower(string(event.Button)),
	)

	var otherID string
	var fromOther bool

	for _, b := range p.Buttons.Other {
		if b.Buttons == nil || len(*b.Buttons) == 0 {
			continue
		}
		if !lo.ContainsBy(*b.Buttons, func(button string) bool {
			return strings.EqualFold(button, string(event.Button))
		}) {
			continue
		}

		switch v := b.Sound.(type) {
		case string:
			otherID, fromOther = v, true
		case []any:
			i := chooseIndex(len(v), persistentRandom, seed, scope+":other-any")
			otherID, fromOther = v[i].(string), true
		case []string:
			i := chooseIndex(len(v), persistentRandom, seed, scope+":other")
			otherID, fromOther = v[i], true
		default:
			return "", fmt.Errorf("invalid sound source value: %T", v)
		}
	}

	if fromOther {
		return otherID, nil
	}

	if len(p.Buttons.Default) > 0 {
		return p.Buttons.Default, nil
	}

	i := chooseIndex(len(p.Sources), persistentRandom, seed, scope+":sources")
	return p.Sources[i].ID, nil
}
