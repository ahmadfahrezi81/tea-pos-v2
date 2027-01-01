package tools

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

type FindInput struct {
	Name string `json:"name,omitempty" jsonschema:"a name or part of one; case and accents do not matter; empty lists everyone (at most 50)"`
	Kind string `json:"kind,omitempty" jsonschema:"people or stores; empty looks in both"`
	// Devices is for admins.
	Devices bool `json:"devices,omitempty" jsonschema:"true, for one person and only for admins: the phones they are signed in on, and whether their notifications are on"`
}

type FindOutput struct {
	People []FoundPerson `json:"people"`
	Stores []FoundStore  `json:"stores"`
}

type FoundPerson struct {
	ID     string            `json:"id" jsonschema:"for waiting's person filter and later writes"`
	Name   string            `json:"name"`
	Active bool              `json:"active"`
	Owner  bool              `json:"owner,omitempty"`
	Apps   map[string]string `json:"apps,omitempty" jsonschema:"their level in each app they can use"`
	Stores []string          `json:"stores,omitempty" jsonschema:"the stores they are assigned to"`
	// For devices.
	Phones        []FoundPhone      `json:"phones,omitempty"`
	Notifications map[string]string `json:"notifications,omitempty" jsonschema:"on, off, or turned off by an admin, in each app"`
}

type FoundPhone struct {
	ID       string `json:"id"`
	Phone    string `json:"phone"`
	App      string `json:"app"`
	SignedIn string `json:"signedIn"`
	LastUsed string `json:"lastUsed"`
	ThisOne  bool   `json:"thisOne,omitempty" jsonschema:"the phone they are asking from"`
}

type FoundStore struct {
	Name   string `json:"name"`
	Status string `json:"status" jsonschema:"active, fake (a demo) or inactive"`
	Hours  string `json:"hours"`
}

var findTool = define(Tool{
	Name: "find",
	Description: "People and stores by name, or everyone with no name: every match, so two people with one name both come back (ask which one). " +
		"Shows who is active, their apps and stores, and each store's status and hours. No emails, phones or bank details.",
	Access: backofficeRead,
	Routes: []string{"getUac", "listStoreSettings"},
}, func(ctx context.Context, s *Session, in FindInput) (FindOutput, error) {
	out := FindOutput{People: []FoundPerson{}, Stores: []FoundStore{}}
	var stores contract.StoreSettingsListOutput
	if err := s.get(ctx, "/store-settings", nil, &stores.Body); err != nil {
		return out, err
	}
	if in.Kind != "people" {
		found := stores.Body.Stores
		if strings.TrimSpace(in.Name) != "" {
			found = matches(in.Name, found, func(x contract.StoreSettings) string { return x.Name })
		}
		for _, st := range found {
			out.Stores = append(out.Stores, FoundStore{st.Name, st.Status, st.OpenTime + "-" + st.CloseTime})
		}
	}
	if in.Kind == "stores" {
		return out, nil
	}
	var people contract.UacOutput
	if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
		return out, err
	}
	storeName := map[string]string{}
	for _, st := range stores.Body.Stores {
		storeName[st.ID] = st.Name
	}
	// No name is everyone.
	found := people.Body.People
	if strings.TrimSpace(in.Name) != "" {
		if p := s.tagged(in.Name); p != nil {
			found = slices.DeleteFunc(slices.Clone(found), func(x contract.UacPerson) bool { return x.ID != p.ID })
		} else {
			found = matches(strings.TrimPrefix(in.Name, "@"), found, uacName)
		}
	}
	for _, p := range found {
		if len(out.People) == 50 {
			break
		}
		f := FoundPerson{ID: p.ID, Name: p.Name, Active: p.Active, Owner: p.Owner, Apps: map[string]string{}}
		for app, level := range map[string]string{"seller": p.Access.Seller, "backoffice": p.Access.Backoffice,
			"center": p.Access.Center, "chat": p.Access.Chat} {
			if level != "" {
				f.Apps[app] = level
			}
		}
		for _, id := range p.StoreIDs {
			if n := storeName[id]; n != "" {
				f.Stores = append(f.Stores, n)
			}
		}
		out.People = append(out.People, f)
	}
	if !in.Devices {
		return out, nil
	}
	if !s.may(officeAdmin) {
		return FindOutput{}, errNoAccess
	}
	if len(out.People) != 1 {
		return FindOutput{}, errors.New("devices is for one person: say whose, by their full name")
	}
	f := &out.People[0]
	var one contract.UacPersonOutput
	if err := s.get(ctx, "/uac/people/"+f.ID, nil, &one.Body); err != nil {
		return FindOutput{}, err
	}
	for _, p := range one.Body.Push {
		if f.Notifications == nil {
			f.Notifications = map[string]string{}
		}
		f.Notifications[p.App] = map[bool]string{true: "on", false: "off"}[p.On]
		if p.Off {
			f.Notifications[p.App] = "turned off by an admin"
		}
	}
	var phones contract.UacSessionsOutput
	if err := s.get(ctx, "/uac/people/"+f.ID+"/sessions", nil, &phones.Body); err != nil {
		return FindOutput{}, err
	}
	for i, x := range phones.Body.Sessions {
		if i == 20 {
			break
		}
		f.Phones = append(f.Phones, FoundPhone{x.ID, cmp.Or(x.Device, "unknown"), s.appName(x.App), wibTime(x.SignedInAt), wibTime(x.LastSeenAt), x.Current})
	}
	return out, nil
})
