// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fields_test

import (
	"encoding/json"
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract/fields"
)

func Example() {
	set, err := fields.Parse([]string{"id", "meta.kind"})
	if err != nil {
		panic(err)
	}
	var payload any
	if err := json.Unmarshal([]byte(`{"results":[{"id":1,"body":"full","meta":{"kind":"service","extra":true}}],"count":1}`), &payload); err != nil {
		panic(err)
	}
	out, _ := json.Marshal(set.Project(payload))
	fmt.Println(string(out))
	// Output:
	// {"count":1,"results":[{"id":1,"meta":{"kind":"service"}}]}
}
