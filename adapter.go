// Copyright 2026 Yüce Tekol
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific lang

package caddy_tickle

import (
	"encoding/json"

	"codeberg.org/yuce/go-tickle"
	"github.com/caddyserver/caddy/v2/caddyconfig"
)

var _ caddyconfig.Adapter = (*Adapter)(nil)

// Adapter is a Tickle adapter for Caddy
type Adapter struct{}

// Adapt converts a Tickle document to JSON
func (a Adapter) Adapt(body []byte, options map[string]any) (result []byte, warnings []caddyconfig.Warning, err error) {
	m := map[string]any{}
	if err := tickle.Parse(body, m); err != nil {
		return nil, nil, err
	}
	res, err := json.Marshal(m)
	if err != nil {
		return nil, nil, err
	}
	return res, nil, nil
}

func init() {
	caddyconfig.RegisterAdapter("tickle", Adapter{})
}
