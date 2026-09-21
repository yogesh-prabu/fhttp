// Copyright 2026 The Go Authors / NoClient Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

package http2

import (
	"strings"

	"github.com/dunglas/httpsfv"
	http "github.com/yogesh-prabu/fhttp"
)

// parseRFC9218Priority validates the entire RFC 8941 dictionary before reading u.
// A missing, out-of-range, or non-integer urgency leaves the profile default intact.
// Duplicate members follow dictionary semantics: the last value replaces earlier ones.
func parseRFC9218Priority(val string) *PriorityParam {
	dictionary, err := httpsfv.UnmarshalDictionary([]string{val})
	if err != nil {
		return nil
	}
	member, ok := dictionary.Get("u")
	if !ok {
		return nil
	}
	item, ok := member.(httpsfv.Item)
	if !ok {
		return nil
	}
	urgency, ok := item.Value.(int64)
	if !ok || urgency < 0 || urgency > 7 {
		return nil
	}

	// Preserve the existing root-level mapping. This does not implement Chrome's
	// stream dependency tree or imply full browser scheduling parity.
	switch urgency {
	case 0:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 255}
	case 1:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 219}
	case 2:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 182}
	case 3:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 146}
	case 4:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 109}
	case 5:
		return &PriorityParam{StreamDep: 0, Exclusive: true, Weight: 73}
	case 6:
		return &PriorityParam{StreamDep: 0, Exclusive: false, Weight: 20}
	case 7:
		return &PriorityParam{StreamDep: 0, Exclusive: false, Weight: 0}
	default:
		return nil
	}
}

// getPriorityHeader combines field lines before parsing the dictionary. Ambiguous
// differently-cased map keys are ignored rather than resolved in random map order.
func getPriorityHeader(h http.Header) string {
	var values []string
	found := false
	for key, lines := range h {
		if strings.EqualFold(key, "priority") {
			if found {
				return ""
			}
			found = true
			values = lines
		}
	}
	return strings.Join(values, ", ")
}

// resolvePriorityParam determines the stream PriorityParam for a given request.
// It applies Chrome's RFC 9218 priority mapping ONLY if cc.t.EnableRFC9218Priority is true.
// Otherwise, it strictly falls back to cc.t.HeaderPriority (preserving other browser profiles).
func (cc *ClientConn) resolvePriorityParam(req *http.Request) (PriorityParam, bool) {
	if cc.t != nil && cc.t.EnableRFC9218Priority && req != nil {
		if prioStr := getPriorityHeader(req.Header); prioStr != "" {
			if param := parseRFC9218Priority(prioStr); param != nil {
				return *param, true
			}
		}
	}

	if cc.t != nil && cc.t.HeaderPriority != nil {
		return *cc.t.HeaderPriority, false
	}

	return PriorityParam{
		Exclusive: true,
		Weight:    255,
		StreamDep: 0,
	}, false
}
