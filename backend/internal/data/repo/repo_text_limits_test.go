package repo

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

// The API validation counts characters, so the database layer has to as well.
// Otherwise a text within the documented limit fails on save with a 500.
func TestEntityUpdate_TextLimitsCountCharacters(t *testing.T) {
	const char = "á" // 2 bytes in UTF-8

	fields := []struct {
		name  string
		limit int
		set   func(u *EntityUpdate, v string)
	}{
		{"name", 255, func(u *EntityUpdate, v string) { u.Name = v }},
		{"description", 1000, func(u *EntityUpdate, v string) { u.Description = v }},
		{"notes", 1000, func(u *EntityUpdate, v string) { u.Notes = v }},
		{"serial number", 255, func(u *EntityUpdate, v string) { u.SerialNumber = v }},
		{"model number", 255, func(u *EntityUpdate, v string) { u.ModelNumber = v }},
		{"manufacturer", 255, func(u *EntityUpdate, v string) { u.Manufacturer = v }},
		{"warranty details", 1000, func(u *EntityUpdate, v string) { u.WarrantyDetails = v }},
		{"sold notes", 1000, func(u *EntityUpdate, v string) { u.SoldNotes = v }},
	}

	ctx := context.Background()
	item := useSearchableItem(t, "text limits", nil)

	for _, f := range fields {
		t.Run(f.name, func(t *testing.T) {
			update := func(chars int) EntityUpdate {
				u := EntityUpdate{ID: item.ID, Name: "text limits", Quantity: 1, EntityTypeID: item.EntityType.ID}
				f.set(&u, strings.Repeat(char, chars))
				return u
			}

			atLimit := update(f.limit)
			require.NoError(t, validate.Check(atLimit))
			_, err := tRepos.Entities.UpdateByGroup(ctx, tGroup.ID, atLimit)
			require.NoError(t, err)

			// Over the limit, the API validation has to reject it (422).
			assert.Error(t, validate.Check(update(f.limit+1)))
		})
	}
}
