package app

import (
	"fmt"
	"strings"

	"github.com/RaSan147/keyboardsounds-prime/backend/listener/listenertypes"
	"github.com/RaSan147/keyboardsounds-prime/backend/profile"
	"github.com/samber/lo"
)

// pickKeyboardSourceID resolves which profile source ID to use for this key event:
// Other keys (last match wins if multiple rows match) → Default slice → Sources list.
func (m *Application) pickKeyboardSourceID(p *profile.Profile, event listenertypes.KeyEvent, persistentRandom bool, seed uint64) (string, error) {
	scope := fmt.Sprintf(
		"keyboard-source:%s:%d:%s",
		p.Details.Name,
		event.Key.Code,
		strings.ToLower(event.Key.Name),
	)

	var otherID string
	var fromOther bool

	for _, entry := range p.Keys.Other {
		if entry.Keys == nil || len(*entry.Keys) == 0 {
			continue
		}
		matched := lo.ContainsBy(*entry.Keys, func(key string) bool {
			return strings.EqualFold(key, event.Key.Name) || strings.EqualFold(key, fmt.Sprintf("%d", event.Key.Code))
		})
		if !matched {
			continue
		}

		switch v := entry.Sound.(type) {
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

	if len(p.Keys.Default) > 0 {
		i := chooseIndex(len(p.Keys.Default), persistentRandom, seed, scope+":default")
		return p.Keys.Default[i], nil
	}

	i := chooseIndex(len(p.Sources), persistentRandom, seed, scope+":sources")
	return p.Sources[i].ID, nil
}
