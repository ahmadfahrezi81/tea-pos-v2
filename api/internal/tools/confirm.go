package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

var errSomeoneElses = errors.New("that preview was made for someone else: make it again")

// ErrPreviewChanged: something in the preview changed since it was shown, so nothing was saved.
var ErrPreviewChanged = errors.New("preview_changed: some of these changed since the preview, so nothing was saved; make it again and show the new preview")

type ConfirmInput struct {
	Preview string `json:"preview" jsonschema:"the preview, unchanged"`
}

type ConfirmOutput struct {
	Saved        bool   `json:"saved" jsonschema:"saved now; false when alreadySaved"`
	AlreadySaved bool   `json:"alreadySaved,omitempty" jsonschema:"this preview was confirmed before: nothing new was saved; what follows is the first save's"`
	Decision     string `json:"decision,omitempty" jsonschema:"approve's: approve or reject"`
	Commissions  int64  `json:"commissions,omitempty" jsonschema:"approve's: how many commissions were decided"`
	Claims       int64  `json:"claims,omitempty" jsonschema:"approve's: how many claims were decided"`
	Posted       string `json:"posted,omitempty" jsonschema:"post's: the chat it went to"`
	Tagged       int    `json:"tagged,omitempty" jsonschema:"post's: how many people it tagged"`
	// Purchases are buy's: their ids, for cost.
	Purchases []string `json:"purchases,omitempty" jsonschema:"buy's: the purchases saved, by id, for cost"`
}

var confirmTool = define(Tool{
	Name: "confirm",
	Description: "Saves what the person said yes to, from a preview, unchanged. A decision is all or nothing: " +
		"if any row changed since the preview (someone decided it, or the payout was paid), nothing is saved; call approve again " +
		"and show the new preview. A post goes into the chat under the person's name, marked via Assistant. What was bought, counted or paid for Supply is saved whole or not at all. " +
		"Confirming the same preview twice saves once.",
	Access:   backofficeRead,
	Write:    true,
	Confirms: true,
}, func(ctx context.Context, s *Session, in ConfirmInput) (ConfirmOutput, error) {
	return Confirm(ctx, s, strings.TrimSpace(in.Preview))
})

// Confirm saves a preview, once however often it is called: the person's tap on a card, or /mcp's confirm.
func Confirm(ctx context.Context, s *Session, token string) (ConfirmOutput, error) {
	kind, err := domain.PreviewKind(token, s.SigningKey)
	if err != nil {
		return ConfirmOutput{}, err
	}
	// The key is the preview's own: a second confirm is answered with the first one's result.
	sum := sha256.Sum256([]byte(token))
	key := hex.EncodeToString(sum[:])
	switch kind {
	case domain.PreviewDecision:
		return confirmDecision(ctx, s, token, key)
	case domain.PreviewPost:
		return confirmPost(ctx, s, token, key)
	case domain.PreviewSupply:
		return confirmSupply(ctx, s, token, key)
	}
	return ConfirmOutput{}, domain.ErrPreviewBad
}
