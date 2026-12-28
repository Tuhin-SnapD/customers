// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package accounts

import (
	"testing"
	"time"

	"github.com/moov-io/base"
	"github.com/moov-io/customers/pkg/client"

	"github.com/stretchr/testify/require"
)

// getLatestAccountOFACSearch has to read the SDN name and the SDN type from
// their own columns; binding the name column into SdnType and skipping it
// returns the name as the type and loses the name.
func TestGetLatestAccountOFACSearchReadsNameAndType(t *testing.T) {
	repo := setupTestAccountRepository(t)
	accountID := base.ID()

	search := &client.OfacSearch{
		EntityID:  "123",
		SdnName:   "dummy_sdn",
		SdnType:   "dummy_sdn_type",
		Match:     10.2,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.saveAccountOFACSearch(accountID, search))

	got, err := repo.getLatestAccountOFACSearch(accountID)
	require.NoError(t, err)
	require.NotNil(t, got)

	require.Equal(t, "123", got.EntityID)
	require.Equal(t, "dummy_sdn", got.SdnName)
	require.Equal(t, "dummy_sdn_type", got.SdnType)
	require.InDelta(t, 10.2, got.Match, 0.01)
}
