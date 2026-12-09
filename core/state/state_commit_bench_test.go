// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package state

import (
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/params"
)

func BenchmarkStateCommit(b *testing.B) {
	scenarios := []struct {
		accounts int
		slots    int
	}{
		{accounts: 100, slots: 10},
		{accounts: 500, slots: 10},
		{accounts: 1000, slots: 10},
		{accounts: 100, slots: 100},
	}

	for _, scenario := range scenarios {
		name := fmt.Sprintf(
			"accounts=%d/slots=%d",
			scenario.accounts,
			scenario.slots,
		)

		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				// Exclude fixture construction from the measured time.
				b.StopTimer()

				// TODO: Create a fresh StateDB and backing database.
				// TODO: Populate accounts and storage.
				// TODO: Modify the storage slots.

				state := makeBenchmarkState(
					b,
					scenario.accounts,
					scenario.slots,
				)

				b.StartTimer()

				// Use the same commit path as the production code.
				_, err := state.Commit(
					params.Rules{
						// Configure the appropriate fork rules.
					},
					1,
				)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
