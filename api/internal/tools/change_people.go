package tools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

var (
	chatMember = auth.App(auth.Chat, auth.Member)
	chatAdmin  = auth.App(auth.Chat, auth.Admin)
)

// --- chat ---

type ChangeChatInput struct {
	ChangeIn
	Action  string   `json:"action" jsonschema:"reply (in a message's thread), edit or delete (a message), react, unreact, new_group, rename_group, archive_group, bring_back_group, group_people, follow, unfollow or clear (every message of a chat, the owner only)"`
	Chat    string   `json:"chat" jsonschema:"the chat's name; new_group: the new one's"`
	Message string   `json:"message,omitempty" jsonschema:"reply, edit, delete, react and unreact: the message's id from chats"`
	Text    string   `json:"text,omitempty" jsonschema:"reply and edit: the words, as the person would write them, in their language. @Full Name tags someone"`
	Emoji   string   `json:"emoji,omitempty" jsonschema:"react and unreact: one emoji"`
	Name    string   `json:"name,omitempty" jsonschema:"rename_group: the new name"`
	Add     []string `json:"add,omitempty" jsonschema:"new_group and group_people: people to put in, by name"`
	Remove  []string `json:"remove,omitempty" jsonschema:"group_people: people to take out"`
}

func (in ChangeChatInput) action() string { return in.Action }

var changeChatTool = changes(Tool{
	Name: "change_chat",
	Description: "Prepares a change in chat: a reply in a thread, a message of theirs edited (within 15 minutes) or deleted, a reaction, or, for chat admins, a group made, renamed, archived or its people changed. " +
		"A new message in a chat is post.",
	Access: chatMember,
	Routes: []string{"listChatChannels", "listChatThread"},
}, map[string]changeAction[ChangeChatInput]{
	"reply": {Action{"postChatMessage", chatMember}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, m, err := s.chatMessage(ctx, in, c)
		if err != nil {
			return err
		}
		if ch.ReadOnly {
			return errors.New("that chat is read only")
		}
		text := strings.TrimSpace(in.Text)
		if text == "" {
			return missing("text", "what should it say?")
		}
		if everyone, _ := domain.Mentions(text, nil); everyone {
			return errors.New("never tag everyone: name the people instead")
		}
		c.Title = s.say("Reply in a thread", "Balas di thread")
		c.set(s.say("Reply", "Balasan"), "", text)
		c.to(http.MethodPost, "/chat/channels/"+ch.ID+"/messages", map[string]string{"body": text, "thread": m.ID})
		return nil
	}},
	"edit": {Action{"editChatMessage", chatMember}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, m, err := s.chatMessage(ctx, in, nil)
		if err != nil {
			return err
		}
		at, _ := time.Parse(time.RFC3339Nano, m.At)
		switch text := strings.TrimSpace(in.Text); {
		case m.AuthorID != s.UserID || m.Answer != nil:
			return errors.New("only their own messages can be edited")
		case time.Since(at) > 15*time.Minute:
			return errors.New("a message can be edited for 15 minutes, and this one is older")
		case text == "":
			return missing("text", "what should it say?")
		default:
			c.Title, c.untried = s.say("Edit a message", "Ubah pesan"), true
			c.name("Chat", s.channelName(ch))
			c.set(s.say("Message", "Pesan"), m.Body, text)
			c.to(http.MethodPatch, "/chat/channels/"+ch.ID+"/messages/"+m.ID, map[string]string{"body": text})
		}
		return nil
	}},
	"delete": {Action{"deleteChatMessage", chatMember}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, m, err := s.chatMessage(ctx, in, c)
		if err != nil {
			return err
		}
		if m.AuthorID != s.UserID && !s.may(chatAdmin) {
			return errors.New("only their own messages can be deleted: anyone else's takes a chat admin")
		}
		c.Title, c.Delete, c.untried = s.say("Delete a message", "Hapus pesan"), true, true
		c.to(http.MethodDelete, "/chat/channels/"+ch.ID+"/messages/"+m.ID, nil)
		return nil
	}},
	"react":   {Action{"addChatReaction", chatMember}, react(http.MethodPut)},
	"unreact": {Action{"removeChatReaction", chatMember}, react(http.MethodDelete)},
	"new_group": {Action{"createChatGroup", chatAdmin}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		people, err := s.chatPeople(ctx, "")
		if err != nil {
			return err
		}
		ids, err := s.someChatPeople(nil, in.Add, nil, people)
		if err != nil {
			return err
		}
		name := strings.TrimSpace(in.Chat)
		if name == "" || len(ids) == 0 {
			return missing("chat, add", "what is the group called, and who is in it?")
		}
		c.Title = s.say("New group chat", "Grup chat baru")
		c.set(s.say("Group", "Grup"), "", name)
		c.set(s.say("People", "Orang"), "", chatNames(ids, people))
		if !slices.Contains(ids, s.UserID) {
			c.warn(s.say("You are not in it yourself.", "Kamu sendiri tidak ada di dalamnya."))
		}
		c.to(http.MethodPost, "/chat/groups", contract.ChatGroupBody{Name: name, Members: ids})
		return nil
	}},
	"rename_group": {Action{"updateChatGroup", chatAdmin}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, err := s.group(ctx, in.Chat, c)
		if err != nil {
			return err
		}
		name := strings.TrimSpace(in.Name)
		if name == "" {
			return missing("name", "what should it be called?")
		}
		c.Title = s.say("Rename a group", "Ubah nama grup")
		c.Rows = nil
		c.set(s.say("Group", "Grup"), ch.Name, name)
		c.to(http.MethodPatch, "/chat/groups/"+ch.ID, map[string]string{"name": name})
		return nil
	}},
	"archive_group":    {Action{"updateChatGroup", chatAdmin}, archive(true)},
	"bring_back_group": {Action{"updateChatGroup", chatAdmin}, archive(false)},
	"group_people": {Action{"setChatGroupMembers", chatAdmin}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, err := s.group(ctx, in.Chat, c)
		if err != nil {
			return err
		}
		people, err := s.chatPeople(ctx, ch.ID)
		if err != nil {
			return err
		}
		was := []string{}
		for _, p := range people {
			if p.In {
				was = append(was, p.ID)
			}
		}
		ids, err := s.someChatPeople(was, in.Add, in.Remove, people)
		if err != nil {
			return err
		}
		c.Title = s.say("Change a group's people", "Ubah orang di grup")
		c.set(s.say("People", "Orang"), chatNames(was, people), chatNames(ids, people))
		c.to(http.MethodPut, "/chat/groups/"+ch.ID+"/members", map[string][]string{"members": ids})
		return nil
	}},
	"follow":   {Action{"followChatChannel", chatAdmin}, follow(true)},
	"unfollow": {Action{"unfollowChatChannel", chatAdmin}, follow(false)},
	"clear": {Action{"clearChat", chatMember}, func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		if !s.Me.Owner {
			return errNoAccess
		}
		ch, err := s.channel(ctx, in.Chat)
		if err != nil {
			return err
		}
		var one contract.ChatChannelOutput
		if err := s.get(ctx, "/chat/channels/"+ch.ID, nil, &one.Body); err != nil {
			return err
		}
		c.Title, c.Delete, c.untried = s.say("Clear a chat", "Kosongkan chat"), true, true
		c.name("Chat", s.channelName(ch))
		c.name(s.say("Messages", "Pesan"), fmt.Sprint(one.Body.Messages))
		c.warn(s.say("Every message goes, for everyone in it. Nobody can bring them back in the app.", "Semua pesan hilang, untuk semua orang di dalamnya. Tidak bisa dikembalikan dari app."))
		c.to(http.MethodPost, "/chat/channels/"+ch.ID+"/clear", nil)
		return nil
	}},
})

// chatMessage is the message an action is about, said on its card when there is one.
func (s *Session) chatMessage(ctx context.Context, in ChangeChatInput, c *change) (ch contract.ChatChannel, m contract.ChatMessage, err error) {
	want, err := id(in.Message, "chats")
	if err != nil {
		return ch, m, err
	}
	if ch, err = s.channel(ctx, in.Chat); err != nil {
		return ch, m, err
	}
	var t contract.ChatThreadOutput
	if err := s.get(ctx, "/chat/channels/"+ch.ID+"/threads/"+want, nil, &t.Body); err != nil {
		return ch, m, err
	}
	i := slices.IndexFunc(t.Body.Items, func(x contract.ChatMessage) bool { return x.ID == want })
	if i < 0 || t.Body.Items[i].Deleted {
		return ch, m, errors.New("that message is no longer there")
	}
	m = t.Body.Items[i]
	if c != nil {
		c.name("Chat", s.channelName(ch))
		what := cmp.Or(m.Body, s.say("(a photo or a card)", "(foto atau kartu)"))
		c.name(cmp.Or(m.Author, "tea-pos"), shortened(what, 200))
	}
	return ch, m, nil
}

func shortened(text string, n int) string {
	if r := []rune(text); len(r) > n {
		return string(r[:n]) + "…"
	}
	return text
}

func react(method string) func(context.Context, *Session, ChangeChatInput, *change) error {
	return func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, m, err := s.chatMessage(ctx, in, c)
		if err != nil {
			return err
		}
		emoji := strings.TrimSpace(in.Emoji)
		if emoji == "" {
			return missing("emoji", "which emoji?")
		}
		i := slices.IndexFunc(m.Reactions, func(r contract.ChatReaction) bool { return r.Emoji == emoji })
		if mine := i >= 0 && m.Reactions[i].Mine; mine == (method == http.MethodPut) {
			return nil
		}
		c.untried = true
		if method == http.MethodPut {
			c.Title = s.say("React to a message", "Beri reaksi")
			c.set(s.say("Reaction", "Reaksi"), "", emoji)
		} else {
			c.Title = s.say("Take a reaction back", "Batalkan reaksi")
			c.set(s.say("Reaction", "Reaksi"), emoji, "")
		}
		c.to(method, "/chat/channels/"+ch.ID+"/messages/"+m.ID+"/reactions/"+url.PathEscape(emoji), nil)
		return nil
	}
}

func archive(on bool) func(context.Context, *Session, ChangeChatInput, *change) error {
	return func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, err := s.group(ctx, in.Chat, c)
		if err != nil || ch.Archived == on {
			return err
		}
		c.changed = true
		c.Title = s.say("Bring a group back", "Kembalikan grup")
		if on {
			c.Title = s.say("Archive a group", "Arsipkan grup")
			c.warn(s.say("Nobody can post in it any more. Everything in it stays readable.", "Tidak ada yang bisa kirim pesan lagi. Isinya tetap bisa dibaca."))
		}
		c.to(http.MethodPatch, "/chat/groups/"+ch.ID, map[string]bool{"archived": on})
		return nil
	}
}

func follow(on bool) func(context.Context, *Session, ChangeChatInput, *change) error {
	return func(ctx context.Context, s *Session, in ChangeChatInput, c *change) error {
		ch, err := s.channel(ctx, in.Chat)
		if err != nil || ch.Following == on {
			return err
		}
		if on && ch.Mine {
			return errors.New("they are in that chat already, so there is nothing to follow")
		}
		c.changed, c.untried = true, true
		c.name("Chat", s.channelName(ch))
		if on {
			c.Title = s.say("Follow a chat", "Ikuti chat")
			c.warn(s.say("Its messages count and notify you from now on.", "Pesannya mulai dihitung dan memberi notifikasi."))
			c.to(http.MethodPut, "/chat/channels/"+ch.ID+"/follow", nil)
		} else {
			c.Title = s.say("Stop following a chat", "Berhenti mengikuti chat")
			c.to(http.MethodDelete, "/chat/channels/"+ch.ID+"/follow", nil)
		}
		return nil
	}
}

// group is a group chat by name; its routes can't be tried.
func (s *Session) group(ctx context.Context, name string, c *change) (contract.ChatChannel, error) {
	ch, err := s.channel(ctx, name)
	if err != nil {
		return ch, err
	}
	if ch.Kind != "group" {
		return ch, fmt.Errorf("%s is not a group: its people come by themselves", s.channelName(ch))
	}
	c.untried = true
	c.name(s.say("Group", "Grup"), ch.Name)
	return ch, nil
}

func (s *Session) chatPeople(ctx context.Context, group string) ([]contract.ChatPerson, error) {
	q := url.Values{}
	if group != "" {
		q.Set("group", group)
	}
	var out contract.ChatPeopleOutput
	err := s.get(ctx, "/chat/people", q, &out.Body)
	return out.Body.People, err
}

func chatNames(ids []string, people []contract.ChatPerson) string {
	return namesIn(ids, people, func(p contract.ChatPerson) string { return p.Name }, func(p contract.ChatPerson) string { return p.ID })
}

func (s *Session) someChatPeople(was, add, remove []string, people []contract.ChatPerson) ([]string, error) {
	return somePeople(s, was, add, remove, people, func(p contract.ChatPerson) string { return p.Name }, func(p contract.ChatPerson) string { return p.ID }, "person with chat")
}

// somePeople is someMore for people: tagged ones are found by their id, and never every.
func somePeople[T any](s *Session, was, add, remove []string, all []T, nameOf, idOf func(T) string, what string) ([]string, error) {
	out := append([]string{}, was...)
	for _, name := range remove {
		p, err := matchPerson(s, name, all, nameOf, idOf, what)
		if err != nil {
			return nil, err
		}
		out = slices.DeleteFunc(out, func(id string) bool { return id == idOf(p) })
	}
	for _, name := range add {
		p, err := matchPerson(s, name, all, nameOf, idOf, what)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, idOf(p)) {
			out = append(out, idOf(p))
		}
	}
	return out, nil
}

// --- pay ---

type ChangePayInput struct {
	ChangeIn
	Action  string   `json:"action" jsonschema:"paid (write down that someone's pay was sent, with the transfer's photo), skip (nothing owed), change_payment, decide_commission or decide_claim (one, also when it was decided before), schedule, add_commission_type, change_commission_type, add_claim_type, change_claim_type, claim_people (who may claim a type), person_commission or person_claims"`
	Person  string   `json:"person,omitempty" jsonschema:"paid, skip, change_payment, decide_…, person_commission and person_claims: whose"`
	Period  string   `json:"period,omitempty" jsonschema:"paid, skip, change_payment and decide_…: as in pay; current by default"`
	Amount  int64    `json:"amount,omitempty" jsonschema:"whole Rupiah. add_claim_type: what one claim is worth, always needed. paid and change_payment: what was really sent, when it is not the total"`
	Photo   int      `json:"photo,omitempty" jsonschema:"paid and change_payment: which photo of the question is the transfer, 1 for the first"`
	Note    string   `json:"note,omitempty" jsonschema:"paid, skip and change_payment: for the staff member, on their payslip"`
	ID      string   `json:"id,omitempty" jsonschema:"decide_…: its id from pay with rows"`
	Status  string   `json:"status,omitempty" jsonschema:"decide_…: approved, rejected, or pending to take a decision back"`
	Every   string   `json:"every,omitempty" jsonschema:"schedule: weekly, bi_weekly or four_weekly. add_claim_type: daily, weekly, monthly or one_time"`
	Type    string   `json:"type,omitempty" jsonschema:"the commission or claim type's name; add_…: the new one's. person_commission: none takes it away"`
	Name    string   `json:"name,omitempty" jsonschema:"change_commission_type and change_claim_type: the new name"`
	Rate    int64    `json:"rate,omitempty" jsonschema:"commission types: whole Rupiah per cup"`
	Enabled string   `json:"enabled,omitempty" jsonschema:"change_commission_type and change_claim_type: yes or no"`
	Source  string   `json:"source,omitempty" jsonschema:"add_claim_type: manual (staff send it, the default), auto_submit (made for them, an admin reviews) or auto (approved by itself after enough hours)"`
	Hours   float64  `json:"hours,omitempty" jsonschema:"add_claim_type with auto: hours worked that day"`
	Add     []string `json:"add,omitempty" jsonschema:"claim_people: people; person_claims: claim types"`
	Remove  []string `json:"remove,omitempty" jsonschema:"claim_people: people; person_claims: claim types"`
}

func (in ChangePayInput) action() string { return in.Action }

func commissionName(t contract.CommissionType) string { return t.Name }
func claimTypeName(t contract.ClaimType) string       { return t.Name }
func claimTypeID(t contract.ClaimType) string         { return t.ID }

var changePayTool = changes(Tool{
	Name: "change_pay",
	Description: "Prepares a change in pay: a payout written down as sent or skipped, one commission or claim decided or taken back, the pay schedule, commission and claim types, and who has which. " +
		"It never sends money: the person does that at their bank first. Approving or rejecting what is waiting, one or many, is approve.",
	Access: officeAdmin,
	Routes: []string{"getPayPeriodAt", "getPayslip", "getPayPeriod", "listCommissionTypes", "listClaimTypes", "listClaimEligible", "getUac"},
}, map[string]changeAction[ChangePayInput]{
	"paid": {Action{"settlePayout", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.payslip(ctx, in, c)
		if err != nil {
			return err
		}
		photo, err := s.photo(in.Photo)
		if err != nil {
			return err
		}
		if photo == "" {
			return missing("photo", "send a photo of the transfer first: pay is only written down with it")
		}
		sent := kept(in.Amount, p.Total)
		c.Title = s.say("Pay sent", "Gaji sudah dikirim")
		c.name(s.say("Owed", "Terutang"), rp(p.Total))
		c.set(s.say("Sent", "Dikirim"), "", rp(sent))
		c.set(s.say("Transfer's photo", "Bukti transfer"), "", s.say("The photo you sent", "Foto yang kamu kirim"))
		c.name(s.say("Note", "Catatan"), in.Note)
		if sent < p.Total {
			c.warn(s.say("Less than what is owed.", "Kurang dari yang terutang."))
		}
		c.warn(s.say("They are told their pay was sent. This does not send money.", "Orangnya diberi tahu gajinya sudah dikirim. Ini tidak mengirim uang."))
		c.to(http.MethodPost, "/pay/payouts/"+p.ID+"/settle", map[string]any{"status": "paid", "sent": sent, "notes": in.Note, "assistantPhoto": photo})
		return nil
	}},
	"skip": {Action{"settlePayout", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.payslip(ctx, in, c)
		if err != nil {
			return err
		}
		c.Title = s.say("Skip a payout", "Lewati pembayaran")
		c.name(s.say("Owed", "Terutang"), rp(p.Total))
		c.set("Status", s.say("Not paid yet", "Belum dibayar"), s.say("Skipped", "Dilewati"))
		c.name(s.say("Note", "Catatan"), in.Note)
		if p.Total > 0 {
			c.warn(s.say("Something is owed for this period, and it will not be paid.", "Masih ada yang terutang untuk periode ini, dan tidak akan dibayar."))
		}
		c.to(http.MethodPost, "/pay/payouts/"+p.ID+"/settle", map[string]any{"status": "skipped", "notes": in.Note})
		return nil
	}},
	"change_payment": {Action{"changePayment", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.payslip(ctx, in, c)
		if err != nil {
			return err
		}
		if p.Status != "paid" {
			return errors.New("it is not paid yet: use paid")
		}
		photo, err := s.photo(in.Photo)
		if err != nil {
			return err
		}
		was := cmp.Or(p.Sent, p.Total)
		sent, note := kept(in.Amount, was), kept(in.Note, p.Notes)
		c.Title = s.say("Change a payment", "Ubah pembayaran")
		c.keep(s.say("Sent", "Dikirim"), rp(was), rp(sent))
		c.set(s.say("Note", "Catatan"), p.Notes, note)
		body := map[string]any{"sent": sent, "notes": note}
		if photo != "" {
			body["assistantPhoto"] = photo
			c.set(s.say("Transfer's photo", "Bukti transfer"), s.say("The one there", "Yang ada"), s.say("The photo you sent", "Foto yang kamu kirim"))
		}
		c.to(http.MethodPut, "/pay/payouts/"+p.ID+"/payment", body)
		return nil
	}},
	"decide_commission": {Action{"decideCommission", officeAdmin}, decide("/pay/commissions/", func(p contract.Payslip) []PayRow {
		return paySlip(contract.Payslip{Commissions: p.Commissions}).Rows
	})},
	"decide_claim": {Action{"decideClaim", officeAdmin}, decide("/pay/claims/", func(p contract.Payslip) []PayRow {
		return paySlip(contract.Payslip{Claims: p.Claims}).Rows
	})},
	"schedule": {Action{"setPaySchedule", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		words := map[string]string{"weekly": s.say("Weekly", "Mingguan"), "bi_weekly": s.say("Every 2 weeks", "Dua mingguan"), "four_weekly": s.say("Every 4 weeks", "Tiap 4 week")}
		if words[in.Every] == "" {
			return missing("every", "weekly, every 2 weeks or every 4 weeks?")
		}
		var now contract.PayPeriodOutput
		if err := s.get(ctx, "/pay/period", nil, &now.Body); err != nil {
			return err
		}
		c.Title = s.say("Change the pay schedule", "Ubah jadwal gaji")
		c.set(s.say("Everyone is paid", "Semua orang digaji"), words[now.Body.Frequency], words[in.Every])
		c.name(s.say("Period now", "Periode sekarang"), s.day(now.Body.Start)+" - "+s.day(now.Body.End))
		if now.Body.Payouts > 0 {
			c.warn(s.say("This period already has pay counted into it.", "Periode ini sudah ada gaji yang dihitung."))
		}
		c.to(http.MethodPut, "/pay/schedule", map[string]string{"frequency": in.Every})
		return nil
	}},
	"add_commission_type": {Action{"createCommissionType", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		slug, err := slugOf(in.Type)
		if err != nil {
			return err
		}
		if in.Rate <= 0 {
			return missing("rate", "how much per cup?")
		}
		c.Title = s.say("New commission type", "Jenis komisi baru")
		c.set(s.say("Name", "Nama"), "", in.Type)
		c.set(s.say("Per cup", "Per cup"), "", rp(in.Rate))
		c.to(http.MethodPost, "/pay/commission-types", map[string]any{"name": strings.TrimSpace(in.Type), "slug": slug, "ratePerCup": in.Rate})
		return nil
	}},
	"change_commission_type": {Action{"updateCommissionType", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		var types contract.CommissionTypesOutput
		if err := s.get(ctx, "/pay/commission-types", nil, &types.Body); err != nil {
			return err
		}
		t, err := match(in.Type, types.Body.Types, commissionName, "commission type")
		if err != nil {
			return err
		}
		body := map[string]any{}
		c.Title = s.say("Change a commission type", "Ubah jenis komisi")
		s.typeRows(c, body, in, t.Name, t.Enabled)
		if in.Rate > 0 {
			body["ratePerCup"] = in.Rate
			c.set(s.say("Per cup", "Per cup"), rp(t.RatePerCup), rp(in.Rate))
			c.warn(s.say("For everyone who has it, from the next closed day.", "Untuk semua orang yang memakainya, mulai hari tutup berikutnya."))
		}
		c.to(http.MethodPatch, "/pay/commission-types/"+t.ID, body)
		return nil
	}},
	"add_claim_type": {Action{"createClaimType", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		slug, err := slugOf(in.Type)
		if err != nil {
			return err
		}
		often := s.claimOften(in.Every)
		if in.Amount <= 0 {
			return missing("amount", "how much is one claim, in whole Rupiah?")
		}
		if often == "" {
			return missing("every", "is it per day, week, month or only once?")
		}
		source := cmp.Or(in.Source, "manual")
		by := map[string]string{"manual": s.say("Staff send it", "Staf mengajukan"), "auto_submit": s.say("Made for them, an admin reviews", "Dibuat otomatis, admin yang memutuskan"), "auto": s.say("By itself, after enough hours", "Otomatis, setelah cukup jam kerja")}[source]
		if by == "" || (source == "auto" && in.Hours <= 0) {
			return errors.New("source: manual, auto_submit, or auto with hours")
		}
		body := map[string]any{"name": strings.TrimSpace(in.Type), "slug": slug, "frequency": in.Every, "amount": in.Amount, "source": source}
		c.Title = s.say("New claim type", "Jenis klaim baru")
		c.set(s.say("Name", "Nama"), "", in.Type)
		c.set(s.say("Amount", "Jumlah"), "", rp(in.Amount))
		c.set(s.say("How often", "Frekuensi"), "", often)
		c.set(s.say("How", "Caranya"), "", by)
		if source == "auto" {
			body["autoThresholdHours"] = in.Hours
			c.set(s.say("Hours worked", "Jam kerja"), "", fmt.Sprint(in.Hours))
		}
		c.to(http.MethodPost, "/pay/claim-types", body)
		return nil
	}},
	"change_claim_type": {Action{"updateClaimType", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		t, _, err := s.claimType(ctx, in.Type)
		if err != nil {
			return err
		}
		if in.Amount != 0 {
			return errors.New("a claim type's amount never changes: make a new type and turn this one off")
		}
		body := map[string]any{}
		c.Title = s.say("Change a claim type", "Ubah jenis klaim")
		s.typeRows(c, body, in, t.Name, t.Enabled)
		c.to(http.MethodPatch, "/pay/claim-types/"+t.ID, body)
		return nil
	}},
	"claim_people": {Action{"setClaimEligible", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		t, _, err := s.claimType(ctx, in.Type)
		if err != nil {
			return err
		}
		var may contract.ClaimEligibleOutput
		if err := s.get(ctx, "/pay/claim-types/"+t.ID+"/eligible", nil, &may.Body); err != nil {
			return err
		}
		var people contract.UacOutput
		if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
			return err
		}
		ids, err := somePeople(s, may.Body.UserIDs, in.Add, in.Remove, people.Body.People, uacName, uacID, "person")
		if err != nil {
			return err
		}
		c.Title = s.say("Who may claim it", "Siapa yang berhak")
		c.name(s.say("Claim type", "Jenis klaim"), t.Name)
		c.set(s.say("People", "Orang"), namesIn(may.Body.UserIDs, people.Body.People, uacName, uacID), namesIn(ids, people.Body.People, uacName, uacID))
		c.to(http.MethodPut, "/pay/claim-types/"+t.ID+"/eligible", map[string][]string{"userIds": ids})
		return nil
	}},
	"person_commission": {Action{"setStaffCommission", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return err
		}
		var types contract.CommissionTypesOutput
		if err := s.get(ctx, "/pay/commission-types", nil, &types.Body); err != nil {
			return err
		}
		c.Title = s.say("Change someone's commission", "Ubah komisi seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		none := s.say("None", "Tidak ada")
		was, now, body := none, none, map[string]any{"commissionTypeId": nil}
		if p.CommissionTypeID != "" {
			was = p.CommissionName + ", " + rp(p.CommissionRate) + "/cup"
		}
		if folded(in.Type) != "none" {
			on := slices.DeleteFunc(types.Body.Types, func(t contract.CommissionType) bool { return !t.Enabled })
			t, err := match(in.Type, on, commissionName, "commission type")
			if err != nil {
				return err
			}
			now, body["commissionTypeId"] = t.Name+", "+rp(t.RatePerCup)+"/cup", t.ID
		}
		c.set(s.say("Commission", "Komisi"), was, now)
		c.to(http.MethodPut, "/pay/staff/"+p.ID+"/commission-type", body)
		return nil
	}},
	"person_claims": {Action{"setStaffClaims", officeAdmin}, func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return err
		}
		_, types, err := s.claimType(ctx, "")
		if err != nil {
			return err
		}
		on := slices.DeleteFunc(types, func(t contract.ClaimType) bool { return !t.Enabled })
		ids, err := someMore(p.ClaimTypeIDs, in.Add, in.Remove, on, claimTypeName, claimTypeID, "claim type")
		if err != nil {
			return err
		}
		c.Title = s.say("Change someone's claims", "Ubah klaim seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		c.set(s.say("May claim", "Boleh klaim"), namesIn(p.ClaimTypeIDs, on, claimTypeName, claimTypeID), namesIn(ids, on, claimTypeName, claimTypeID))
		c.to(http.MethodPut, "/pay/staff/"+p.ID+"/claim-types", map[string][]string{"claimTypeIds": ids})
		return nil
	}},
})

// decide is one commission or claim, whatever was decided on it before.
func decide(path string, rows func(contract.Payslip) []PayRow) func(context.Context, *Session, ChangePayInput, *change) error {
	return func(ctx context.Context, s *Session, in ChangePayInput, c *change) error {
		p, err := s.payslip(ctx, in, c)
		if err != nil {
			return err
		}
		want, err := id(in.ID, "pay with rows")
		if err != nil {
			return err
		}
		words := map[string]string{"pending": s.say("Waiting", "Menunggu"), "approved": s.say("Approved", "Disetujui"), "rejected": s.say("Rejected", "Ditolak")}
		if words[in.Status] == "" {
			return errors.New("status: approved, rejected or pending")
		}
		all := rows(p)
		i := slices.IndexFunc(all, func(x PayRow) bool { return x.ID == want })
		if i < 0 {
			return errors.New("that is not in their pay for this period")
		}
		x := all[i]
		c.Title = s.say("Decide on one item", "Putuskan satu item")
		c.name(cmp.Or(x.Type, map[string]string{"commission": s.say("Commission", "Komisi"), "claim": s.say("Claim", "Klaim")}[x.Kind]), rp(x.Amount))
		c.name(s.say("Day", "Hari"), s.day(x.Date))
		c.set("Status", words[x.Status], words[in.Status])
		c.to(http.MethodPut, path+want, map[string]string{"status": in.Status})
		return nil
	}
}

func (s *Session) claimOften(f string) string {
	return map[string]string{"daily": s.say("Daily", "Harian"), "weekly": s.say("Weekly", "Mingguan"), "monthly": s.say("Monthly", "Bulanan"), "one_time": s.say("Once", "Sekali")}[f]
}

// claimType is one by name, and all of them; no name: only all of them.
func (s *Session) claimType(ctx context.Context, name string) (one contract.ClaimType, all []contract.ClaimType, err error) {
	var types contract.ClaimTypesOutput
	if err = s.get(ctx, "/pay/claim-types", nil, &types.Body); err != nil || name == "" {
		return one, types.Body.Types, err
	}
	one, err = match(name, types.Body.Types, claimTypeName, "claim type")
	return one, types.Body.Types, err
}

// typeRows are a commission or claim type's name and whether it is in use.
func (s *Session) typeRows(c *change, body map[string]any, in ChangePayInput, name string, enabled bool) {
	c.keep(s.say("Name", "Nama"), name, kept(strings.TrimSpace(in.Name), name))
	if n := strings.TrimSpace(in.Name); n != "" {
		body["name"] = n
	}
	if on := yesNo(in.Enabled); on != nil {
		body["enabled"] = *on
		c.set(s.say("In use", "Dipakai"), s.yes(enabled), s.yes(*on))
	}
}

var notSlug = regexp.MustCompile(`[^A-Z0-9_]+`)

// slugOf is a type's slug as the Office makes it.
func slugOf(name string) (string, error) {
	slug := strings.Trim(notSlug.ReplaceAllString(strings.ToUpper(folded(name)), "_"), "_")
	if slug == "" {
		return "", missing("type", "what is it called?")
	}
	return slug, nil
}

// payslip is one person's pay in a period, said on the card.
func (s *Session) payslip(ctx context.Context, in ChangePayInput, c *change) (contract.Payslip, error) {
	if in.Person == "" {
		return contract.Payslip{}, missing("person", "whose pay?")
	}
	period, err := s.payPeriod(ctx, in.Period)
	if err != nil {
		return contract.Payslip{}, err
	}
	one, err := matchPerson(s, in.Person, period.People, payoutName, payoutUser, "person in this period")
	if err != nil {
		return contract.Payslip{}, err
	}
	var p contract.PayslipOutput
	if err := s.get(ctx, "/pay/payouts/"+one.ID, nil, &p.Body); err != nil {
		return contract.Payslip{}, err
	}
	c.name(s.say("Person", "Orang"), one.Name)
	c.name(s.say("Period", "Periode"), s.day(one.Start)+" - "+s.day(one.End))
	return p.Body, nil
}

// --- products ---

type ChangeProductInput struct {
	ChangeIn
	Action  string   `json:"action" jsonschema:"add, change, stop_selling or sell_again"`
	Product string   `json:"product" jsonschema:"its name; add: the new one's"`
	Name    string   `json:"name,omitempty" jsonschema:"change: its new name"`
	Price   int64    `json:"price,omitempty" jsonschema:"whole Rupiah"`
	Add     []string `json:"addSupply,omitempty" jsonschema:"the stock's items that also go in it, by name"`
	Remove  []string `json:"removeSupply,omitempty" jsonschema:"items that no longer go in it"`
}

func (in ChangeProductInput) action() string { return in.Action }

var changeProductTool = changes(Tool{
	Name:        "change_products",
	Description: "Prepares a change to what the stores sell: a new product, its name, price or what goes in it, or one no longer sold. Its photo is added in the Office, under More, Products.",
	Access:      officeAdmin,
	Routes:      []string{"listCatalog", "getSupply"},
}, map[string]changeAction[ChangeProductInput]{
	"add": {Action{"createProduct", officeAdmin}, func(ctx context.Context, s *Session, in ChangeProductInput, c *change) error {
		if strings.TrimSpace(in.Product) == "" || in.Price <= 0 {
			return missing("product, price", "what is it called, and what does it cost?")
		}
		c.Title = s.say("New product", "Produk baru")
		in.Name = in.Product
		c.warn(s.say("Sellers can sell it at once.", "Langsung bisa dijual di toko."))
		return s.product(ctx, in, contract.CatalogProduct{Sold: true}, true, c, http.MethodPost, "/catalog")
	}},
	"change": {Action{"updateProduct", officeAdmin}, func(ctx context.Context, s *Session, in ChangeProductInput, c *change) error {
		p, err := s.productCalled(ctx, in.Product)
		if err != nil {
			return err
		}
		c.Title = s.say("Change a product", "Ubah produk")
		if in.Price > 0 && in.Price != p.Price {
			c.warn(s.say("Sellers charge the new price at once. Orders already made keep theirs.", "Harga baru langsung dipakai. Pesanan yang sudah ada tetap harganya."))
		}
		return s.product(ctx, in, p, p.Sold, c, http.MethodPut, "/catalog/"+p.ID)
	}},
	"stop_selling": {Action{"updateProduct", officeAdmin}, sell(false)},
	"sell_again":   {Action{"updateProduct", officeAdmin}, sell(true)},
})

func sell(on bool) func(context.Context, *Session, ChangeProductInput, *change) error {
	return func(ctx context.Context, s *Session, in ChangeProductInput, c *change) error {
		p, err := s.productCalled(ctx, in.Product)
		if err != nil {
			return err
		}
		c.Title = s.say("Sell a product again", "Jual produk lagi")
		if !on {
			c.Title = s.say("Stop selling a product", "Berhenti menjual produk")
			c.warn(s.say("It leaves the seller app at once, and stays in old orders.", "Langsung hilang dari app seller, dan tetap ada di pesanan lama."))
		}
		return s.product(ctx, ChangeProductInput{}, p, on, c, http.MethodPut, "/catalog/"+p.ID)
	}
}

func (s *Session) productCalled(ctx context.Context, name string) (contract.CatalogProduct, error) {
	var all contract.CatalogOutput
	if err := s.get(ctx, "/catalog", nil, &all.Body); err != nil {
		return contract.CatalogProduct{}, err
	}
	return match(name, all.Body.Products, func(p contract.CatalogProduct) string { return p.Name }, "product")
}

func (s *Session) product(ctx context.Context, in ChangeProductInput, was contract.CatalogProduct, sold bool, c *change, method, path string) error {
	b := contract.CatalogChange{Name: kept(strings.TrimSpace(in.Name), was.Name), Price: kept(in.Price, was.Price), ImageURL: was.ImageURL, Sold: sold}
	if b.Price <= 0 {
		return errors.New("price: whole Rupiah above 0")
	}
	c.keep(s.say("Product", "Produk"), was.Name, b.Name)
	c.keep(s.say("Price", "Harga"), money(was.Price), rp(b.Price))
	c.set(s.say("Sold in the stores", "Dijual di toko"), s.yes(was.Sold), s.yes(sold))
	if len(in.Add)+len(in.Remove) > 0 {
		var list contract.SupplyOutput
		if err := s.get(ctx, "/supply", nil, &list.Body); err != nil {
			return err
		}
		name, iid := func(i contract.SupplyItem) string { return i.Name }, func(i contract.SupplyItem) string { return i.ID }
		had := []string{}
		for _, it := range was.Items {
			had = append(had, it.ID)
		}
		ids, err := someMore(had, in.Add, in.Remove, list.Body.Items, name, iid, "item in Supply")
		if err != nil {
			return err
		}
		b.Items = ids
		c.set(s.say("What goes in it", "Isinya"), namesIn(had, list.Body.Items, name, iid), namesIn(ids, list.Body.Items, name, iid))
	}
	c.to(method, path, b)
	return nil
}

// --- stores ---

type ChangeStoreInput struct {
	ChangeIn
	Action  string `json:"action" jsonschema:"add, change or delete"`
	Store   string `json:"store" jsonschema:"its name; add: the new one's, at most 40 letters"`
	Name    string `json:"name,omitempty" jsonschema:"change: its new name, at most 40 letters"`
	Address string `json:"address,omitempty"`
	Opens   string `json:"opens,omitempty" jsonschema:"a time like 08:00"`
	Closes  string `json:"closes,omitempty" jsonschema:"a time like 22:00"`
	Status  string `json:"status,omitempty" jsonschema:"active, fake (a demo store) or inactive (shut down)"`
	ClearIn
}

func (in ChangeStoreInput) action() string { return in.Action }

var changeStoreTool = changes(Tool{
	Name:        "change_stores",
	Description: "Prepares a change to the business's stores: a new one, its name, address, hours or status, or one deleted. Starting a store's day is not here: sellers do that in their app.",
	Access:      officeAdmin,
	Routes:      []string{"listStoreSettings", "getUac"},
}, map[string]changeAction[ChangeStoreInput]{
	"add": {Action{"createStore", officeAdmin}, func(ctx context.Context, s *Session, in ChangeStoreInput, c *change) error {
		if strings.TrimSpace(in.Store) == "" || in.Opens == "" || in.Closes == "" {
			return missing("store, opens, closes", "what is it called, and when does it open and close?")
		}
		in.Name = in.Store
		c.Title = s.say("New store", "Toko baru")
		c.warn(s.say("Set its place on the map in the Office, under More, Store: the weather needs it.", "Atur lokasinya di peta lewat Office, di Lainnya, Toko: cuaca membutuhkannya."))
		return s.storeChange(in, contract.StoreSettings{Status: "active"}, c, http.MethodPost, "/store-settings")
	}},
	"change": {Action{"updateStore", officeAdmin}, func(ctx context.Context, s *Session, in ChangeStoreInput, c *change) error {
		st, err := s.storeSettings(ctx, in.Store)
		if err != nil {
			return err
		}
		if err := s.notThem(ctx, st, c); err != nil {
			return err
		}
		c.Title = s.say("Change a store", "Ubah toko")
		if in.Address+in.Opens+in.Closes+in.Status == "" && len(in.Clear) == 0 {
			c.Title = s.say("Rename a store", "Ganti nama toko")
		}
		return s.storeChange(in, st, c, http.MethodPut, "/store-settings/"+st.ID)
	}},
	"delete": {Action{"deleteStore", officeAdmin}, func(ctx context.Context, s *Session, in ChangeStoreInput, c *change) error {
		st, err := s.storeSettings(ctx, in.Store)
		if err != nil {
			return err
		}
		c.Title, c.Delete, c.untried = s.say("Delete a store", "Hapus toko"), true, true
		c.name(s.say("Store", "Toko"), st.Name)
		c.name("Status", s.storeStatus(st.Status))
		if err := s.notThem(ctx, st, c); err != nil {
			return err
		}
		c.warn(s.say("It is hidden everywhere, for everyone. Its days, orders and pay are kept, but nobody can bring it back in the app.",
			"Hilang di mana-mana, untuk semua orang. Hari, pesanan dan gajinya tetap disimpan, tapi tidak bisa dikembalikan dari app."))
		c.to(http.MethodDelete, "/store-settings/"+st.ID, nil)
		return nil
	}},
})

func (s *Session) storeStatus(st string) string {
	return map[string]string{"active": s.say("Active", "Aktif"), "fake": "Demo", "inactive": s.say("Shut down", "Berhenti")}[st]
}

func (s *Session) storeSettings(ctx context.Context, name string) (contract.StoreSettings, error) {
	var all contract.StoreSettingsListOutput
	if err := s.get(ctx, "/store-settings", nil, &all.Body); err != nil {
		return contract.StoreSettings{}, err
	}
	if p := s.picked(name, TagStore); p != nil {
		if i := slices.IndexFunc(all.Body.Stores, func(x contract.StoreSettings) bool { return x.ID == p.ID }); i >= 0 {
			return all.Body.Stores[i], nil
		}
	}
	if p := s.tagged(name); p != nil {
		return contract.StoreSettings{}, fmt.Errorf("%s was tagged as a person, not as a store: change_people is for them", p.Name)
	}
	return match(name, all.Body.Stores, func(x contract.StoreSettings) string { return x.Name }, "store")
}

// notThem warns when someone here has the store's name too, and the store was not picked from the list.
func (s *Session) notThem(ctx context.Context, st contract.StoreSettings, c *change) error {
	if s.picked(st.Name, TagStore) != nil {
		return nil
	}
	var people contract.UacOutput
	if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
		return err
	}
	if slices.ContainsFunc(people.Body.People, func(p contract.UacPerson) bool { return folded(p.Name) == folded(st.Name) }) {
		c.warn(s.say("Someone here has this name too. This is about the store, not them.", "Ada orang dengan nama ini juga. Ini tentang tokonya, bukan orangnya."))
	}
	return nil
}

func (s *Session) storeChange(in ChangeStoreInput, was contract.StoreSettings, c *change, method, path string) error {
	b := contract.StoreChange{Name: kept(domain.OneLine(in.Name), was.Name), Address: kept(strings.TrimSpace(in.Address), was.Address),
		Latitude: was.Latitude, Longitude: was.Longitude, Status: kept(in.Status, was.Status),
		OpenTime: kept(in.Opens, was.OpenTime), CloseTime: kept(in.Closes, was.CloseTime)}
	if in.cleared("address") {
		b.Address = ""
	}
	if s.storeStatus(b.Status) == "" {
		return errors.New("status: active, fake or inactive")
	}
	if b.Address != was.Address && was.Latitude != nil {
		c.warn(s.say("Its place on the map stays where it was: move it in the Office, under More, Store.", "Lokasinya di peta tetap yang lama: pindahkan lewat Office, di Lainnya, Toko."))
	}
	c.keep(s.say("Store", "Toko"), was.Name, b.Name)
	c.set(s.say("Address", "Alamat"), was.Address, b.Address)
	c.set(s.say("Opens", "Buka"), was.OpenTime, b.OpenTime)
	c.set(s.say("Closes", "Tutup"), was.CloseTime, b.CloseTime)
	c.set("Status", s.storeStatus(was.Status), s.storeStatus(b.Status))
	c.to(method, path, b)
	return nil
}

// --- people ---

type ChangePersonInput struct {
	ChangeIn
	Action  string   `json:"action" jsonschema:"access (their level in the apps, and their stores), turn_off, turn_on, details (name or phone), notifications, groups (their group chats), log_out (every phone), end_session (one phone) or let_in (someone new, by the code on their phone)"`
	Person  string   `json:"person,omitempty" jsonschema:"all but let_in: who"`
	Seller  string   `json:"seller,omitempty" jsonschema:"access and let_in: member or none"`
	Office  string   `json:"office,omitempty" jsonschema:"access and let_in: guest (sees everything, changes nothing), member (the daily work), admin (everything) or none"`
	Center  string   `json:"center,omitempty" jsonschema:"access and let_in: member, admin or none"`
	Chat    string   `json:"chat,omitempty" jsonschema:"access and let_in: member, vip, admin or none"`
	Stores  []string `json:"addStores,omitempty" jsonschema:"access and let_in: stores they work at, by name, or every"`
	NoStore []string `json:"removeStores,omitempty" jsonschema:"access: stores they no longer work at, or every"`
	Name    string   `json:"name,omitempty" jsonschema:"details: their new full name, at most 40 letters"`
	Phone   string   `json:"phone,omitempty" jsonschema:"details: their new number, as the person typed it"`
	App     string   `json:"app,omitempty" jsonschema:"notifications: seller, office or center"`
	On      string   `json:"on,omitempty" jsonschema:"notifications: yes or no"`
	Add     []string `json:"addGroups,omitempty" jsonschema:"groups: group chats to put them in"`
	Remove  []string `json:"removeGroups,omitempty" jsonschema:"groups: group chats to take them out of"`
	Session string   `json:"session,omitempty" jsonschema:"end_session: its id from find with devices"`
	Code    string   `json:"code,omitempty" jsonschema:"let_in: the six numbers on their phone"`
}

func (in ChangePersonInput) action() string { return in.Action }

var changePersonTool = changes(Tool{
	Name: "change_people",
	Description: "Prepares a change to someone who works here: what they may use and at which stores, turned off or on, their name or phone, notifications, group chats, signed out, or someone new let in. " +
		"Only exactly what the person asked: never give more access than they said.",
	Access: officeAdmin,
	Routes: []string{"getUac", "getUacPerson", "listStoreSettings", "getUacChatGroups", "getUacSessions", "findJoinCode"},
}, map[string]changeAction[ChangePersonInput]{
	"access": {Action{"setUacPerson", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personFull(ctx, in.Person)
		if err != nil {
			return err
		}
		if !p.Active {
			return errors.New("they are turned off: use turn_on, with the apps and stores they should get")
		}
		c.Title = s.say("Change what someone may use", "Ubah akses seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		return s.access(ctx, in, p.Access, p.StoreIDs, c, http.MethodPut, "/uac/people/"+p.ID, "")
	}},
	"turn_on": {Action{"setUacPerson", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personFull(ctx, in.Person)
		if err != nil || p.Active {
			return err
		}
		c.Title = s.say("Turn someone back on", "Aktifkan lagi seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		c.set("Status", s.say("Turned off", "Nonaktif"), s.say("Active", "Aktif"))
		return s.access(ctx, in, contract.MeAccess{}, nil, c, http.MethodPut, "/uac/people/"+p.ID, "")
	}},
	"turn_off": {Action{"setUacPerson", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personFull(ctx, in.Person)
		if err != nil || !p.Active {
			return err
		}
		c.Title, c.Delete = s.say("Turn someone off", "Nonaktifkan seseorang"), true
		c.name(s.say("Person", "Orang"), p.Name)
		c.set("Status", s.say("Active", "Aktif"), s.say("Turned off", "Nonaktif"))
		c.warn(s.say("They lose every app and store here at once. Their sales and pay stay.", "Semua aplikasi dan toko di sini langsung hilang untuknya. Penjualan dan gajinya tetap ada."))
		c.to(http.MethodPut, "/uac/people/"+p.ID, contract.UacPersonChange{StoreIDs: []string{}})
		return nil
	}},
	"details": {Action{"setUacDetails", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personFull(ctx, in.Person)
		if err != nil {
			return err
		}
		name, phone := kept(domain.OneLine(in.Name), p.Name), kept(strings.TrimSpace(in.Phone), p.Phone)
		c.Title = s.say("Change someone's details", "Ubah data seseorang")
		if phone == p.Phone {
			c.Title = s.say("Rename a person", "Ganti nama orang")
		}
		c.keep(s.say("Name", "Nama"), p.Name, name)
		// The number they had is never said: tools give no phones.
		if phone != p.Phone {
			c.set(s.say("Phone", "Telepon"), "", phone)
		}
		c.to(http.MethodPut, "/uac/people/"+p.ID+"/details", map[string]string{"fullName": name, "phone": phone})
		return nil
	}},
	"notifications": {Action{"setUacPush", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personFull(ctx, in.Person)
		if err != nil {
			return err
		}
		app := map[string]string{"seller": "seller", "office": office, office: office, "center": auth.Center}[folded(in.App)]
		on := yesNo(in.On)
		if app == "" || on == nil {
			return missing("app, on", "in which app (seller, Office or Tea-Center), and on or off?")
		}
		i := slices.IndexFunc(p.Push, func(x contract.UacPush) bool { return x.App == app })
		if i < 0 {
			return errors.New("they don't use that app, or have no chat, so there are no notifications to change")
		}
		c.Title = s.say("Change someone's notifications", "Ubah notifikasi seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		c.set(s.appName(app), s.onOff(!p.Push[i].Off), s.onOff(*on))
		c.to(http.MethodPut, "/uac/people/"+p.ID+"/push/"+app, map[string]bool{"off": !*on})
		return nil
	}},
	"groups": {Action{"setUacChatGroups", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return err
		}
		var g contract.UserChatGroupsOutput
		if err := s.get(ctx, "/uac/people/"+p.ID+"/chat-groups", nil, &g.Body); err != nil {
			return err
		}
		name, gid := func(x contract.UserChatGroup) string { return x.Name }, func(x contract.UserChatGroup) string { return x.ID }
		was := []string{}
		for _, x := range g.Body.Groups {
			if x.Member {
				was = append(was, x.ID)
			}
		}
		ids, err := someMore(was, in.Add, in.Remove, g.Body.Groups, name, gid, "group chat")
		if err != nil {
			return err
		}
		c.Title = s.say("Change someone's group chats", "Ubah grup chat seseorang")
		c.name(s.say("Person", "Orang"), p.Name)
		c.set(s.say("Group chats", "Grup chat"), namesIn(was, g.Body.Groups, name, gid), namesIn(ids, g.Body.Groups, name, gid))
		c.to(http.MethodPut, "/uac/people/"+p.ID+"/chat-groups", map[string][]string{"groups": ids})
		return nil
	}},
	"log_out": {Action{"logoutUacPerson", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return err
		}
		c.Title, c.changed = s.say("Log someone out", "Logout seseorang"), true
		c.name(s.say("Person", "Orang"), p.Name)
		c.warn(s.say("On every phone, in every app. They can sign in again.", "Di semua HP, di semua aplikasi. Orangnya bisa masuk lagi."))
		c.to(http.MethodPost, "/uac/people/"+p.ID+"/logout", nil)
		return nil
	}},
	"end_session": {Action{"endUacSession", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return err
		}
		want, err := id(in.Session, "find with devices")
		if err != nil {
			return err
		}
		var all contract.UacSessionsOutput
		if err := s.get(ctx, "/uac/people/"+p.ID+"/sessions", nil, &all.Body); err != nil {
			return err
		}
		i := slices.IndexFunc(all.Body.Sessions, func(x contract.UacSession) bool { return x.ID == want })
		if i < 0 {
			return errors.New("that phone is signed out already")
		}
		x := all.Body.Sessions[i]
		if x.Current {
			return errors.New("that is the phone they are on now: they sign out in Account")
		}
		c.Title, c.changed, c.untried = s.say("Log one phone out", "Logout satu HP"), true, true
		c.name(s.say("Person", "Orang"), p.Name)
		c.name(s.say("Phone", "HP"), cmp.Or(x.Device, s.say("Unknown", "Tidak dikenal")))
		c.name("App", s.appName(x.App))
		c.name(s.say("Last used", "Terakhir dipakai"), wibTime(x.LastSeenAt))
		c.to(http.MethodDelete, "/uac/people/"+p.ID+"/sessions/"+want, nil)
		return nil
	}},
	"let_in": {Action{"addUacPerson", officeAdmin}, func(ctx context.Context, s *Session, in ChangePersonInput, c *change) error {
		if !isCode.MatchString(in.Code) {
			return missing("code", "what is the code on their phone? Six numbers")
		}
		var p contract.JoinPersonOutput
		if _, err := s.post(ctx, "/uac/people/find", map[string]string{"code": in.Code}, "", &p.Body); err != nil {
			return err
		}
		if in.Seller+in.Office+in.Center+in.Chat == "" {
			return missing("seller, office, center, chat, addStores", "what may they use: the seller app, the Office, Tea-Center, chat, and at which stores?")
		}
		c.Title = s.say("Let someone in", "Izinkan seseorang masuk")
		c.name(s.say("Person", "Orang"), p.Body.Name)
		return s.access(ctx, in, contract.MeAccess{}, nil, c, http.MethodPost, "/uac/people", in.Code)
	}},
})

var isCode = regexp.MustCompile(`^[0-9]{6}$`)

func (s *Session) appName(app string) string {
	return map[string]string{"seller": s.say("Seller app", "App seller"), office: "Office", auth.Center: "Tea-Center", auth.Chat: "Chat"}[app]
}

// access puts the levels and stores they said on what the person has.
func (s *Session) access(ctx context.Context, in ChangePersonInput, was contract.MeAccess, stores []string, c *change, method, path, code string) error {
	words := map[string]string{"": s.say("None", "Tidak ada"), "guest": s.say("Guest", "Tamu"), "member": s.say("Member", "Anggota"), "vip": "VIP", "admin": "Admin"}
	b := contract.UacPersonChange{Access: contract.MeAccess{Seller: was.Seller, Backoffice: was.Backoffice, Center: was.Center, Chat: was.Chat}, Active: true}
	admin := false
	for _, x := range []struct {
		app, said string
		level     *string
	}{{"seller", in.Seller, &b.Access.Seller}, {office, in.Office, &b.Access.Backoffice}, {auth.Center, in.Center, &b.Access.Center}, {auth.Chat, in.Chat, &b.Access.Chat}} {
		had := *x.level
		if said := folded(x.said); said != "" {
			if said != "none" && !slices.Contains(auth.Levels[x.app], auth.Level(said)) {
				return fmt.Errorf("%s: its levels are none, %s", s.appName(x.app), strings.Trim(fmt.Sprint(auth.Levels[x.app]), "[]"))
			}
			*x.level = strings.TrimSuffix(said, "none")
		}
		c.set(s.appName(x.app), words[had], words[*x.level])
		admin = admin || (*x.level == "admin" && had != "admin")
	}
	if admin {
		c.warn(s.say("An admin sees and changes everything there.", "Admin melihat dan mengubah semuanya di sana."))
	}
	var all contract.StoreSettingsListOutput
	if err := s.get(ctx, "/store-settings", nil, &all.Body); err != nil {
		return err
	}
	name, sid := func(x contract.StoreSettings) string { return x.Name }, func(x contract.StoreSettings) string { return x.ID }
	// Every means the real ones that are open.
	open := slices.DeleteFunc(slices.Clone(all.Body.Stores), func(x contract.StoreSettings) bool { return x.Status != "active" })
	from := all.Body.Stores
	if slices.ContainsFunc(in.Stores, func(n string) bool { return folded(n) == "every" }) {
		from = open
	}
	ids, err := someMore(stores, in.Stores, in.NoStore, from, name, sid, "store")
	if err != nil {
		return err
	}
	b.StoreIDs = ids
	c.set(s.say("Stores", "Toko"), namesIn(stores, all.Body.Stores, name, sid), namesIn(ids, all.Body.Stores, name, sid))
	if code == "" {
		c.to(method, path, b)
		return nil
	}
	c.to(method, path, map[string]any{"code": code, "access": b.Access, "storeIds": b.StoreIDs, "active": true})
	return nil
}
