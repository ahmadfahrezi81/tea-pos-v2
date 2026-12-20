package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// DecisionRow is one commission or claim as a bulk decision saw it.
type DecisionRow struct {
	Kind   string // commission or claim
	ID     string
	Status string
	Amount int64
}

// DecisionDigest fingerprints rows as seen at a preview, so the save can tell whether any changed
// since (RFC: Assistant and MCP, item 38). Order does not matter; each row's own amount does, never a total.
func DecisionDigest(rows []DecisionRow) string {
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = fmt.Sprintf("%s:%s:%s:%d", r.Kind, strings.ToLower(r.ID), r.Status, r.Amount)
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}
