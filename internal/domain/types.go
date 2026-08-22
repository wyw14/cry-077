package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type ID string

func NewID(prefix string) ID {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(fmt.Sprintf("generate id: %v", err))
	}
	prefix = strings.TrimSpace(strings.ToLower(prefix))
	return ID(prefix + "_" + hex.EncodeToString(raw[:]))
}

func (id ID) String() string { return string(id) }

func (id ID) Valid() bool {
	parts := strings.SplitN(string(id), "_", 2)
	if len(parts) != 2 || parts[0] == "" || len(parts[1]) != 24 {
		return false
	}
	_, err := hex.DecodeString(parts[1])
	return err == nil
}

type Role string

const (
	RoleResearcher Role = "researcher"
	RoleExpert     Role = "expert"
	RoleArbiter    Role = "arbiter"
	RoleCurator    Role = "curator"
	RoleAdmin      Role = "admin"
)

type Actor struct {
	ID          ID
	DisplayName string
	Role        Role
	ProjectIDs  []ID
}

func (a Actor) CanAccessProject(projectID ID) bool {
	if a.Role == RoleAdmin {
		return true
	}
	for _, id := range a.ProjectIDs {
		if id == projectID {
			return true
		}
	}
	return false
}

func (a Actor) CanReview() bool {
	return a.Role == RoleExpert || a.Role == RoleArbiter || a.Role == RoleAdmin
}

func (a Actor) CanAdjudicate() bool {
	return a.Role == RoleArbiter || a.Role == RoleAdmin
}

type Version uint64

func (v Version) Next() Version { return v + 1 }

func (v Version) String() string { return strconv.FormatUint(uint64(v), 10) }

type TimeRange struct {
	From *time.Time
	To   *time.Time
}

func (r TimeRange) Contains(value time.Time) bool {
	if r.From != nil && value.Before(*r.From) {
		return false
	}
	if r.To != nil && value.After(*r.To) {
		return false
	}
	return true
}

func copyIDs(values []ID) []ID {
	return append([]ID(nil), values...)
}

func copyStrings(values []string) []string {
	return append([]string(nil), values...)
}
