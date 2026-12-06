/*
 * Copyright (c) 2018 DeineAgentur UG https://www.deineagentur.com. All rights reserved.
 * Licensed under the MIT License. See LICENSE file in the project root for full license information.
 */

package gotext

import (
	"fmt"
	"regexp"
	"strings"
)

var sprintfTokens = regexp.MustCompile(
	`%\(([a-zA-Z0-9_]+)\)[.0-9]*[svTtbcdoqXxUeEfFgGp]` +
		`|%[+#0 \-]*(?:\[\d+\])?(?:\d+|\*)?(?:\.(?:\[\d+\])?(?:\d+|\*)?)?(?:\[\d+\])?%`,
)

// SimplifiedLocale simplified locale like " en_US"/"de_DE "/en_US.UTF-8/zh_CN/zh_TW/el_GR@euro/... to en_US, de_DE, zh_CN, el_GR...
func SimplifiedLocale(lang string) string {
	if idx := strings.IndexAny(lang, ":@."); idx != -1 {
		lang = lang[:idx]
	}
	return strings.TrimSpace(lang)
}

// FormatString applies text formatting only when needed to parse variables.
func FormatString(str string, vars ...any) string {
	if len(vars) > 0 {
		return FormatStringWithArgs(str, vars)
	}

	return str
}

// FormatStringWithArgs applies text formatting as a proxy for fmt.Sprintf.
func FormatStringWithArgs(str string, vars []any) string {
	return fmt.Sprintf(str, vars...)
}

// Appendf applies text formatting only when needed to parse variables.
func Appendf(b []byte, str string, vars ...any) []byte {
	if len(vars) > 0 {
		return fmt.Appendf(b, str, vars...)
	}

	return append(b, str...)
}

// NPrintf support named format
// NPrintf("%(name)s is Type %(type)s", map[string]any{"name": "Gotext", "type": "struct"})
func NPrintf(format string, params map[string]any) {
	f, p := parseSprintf(format, params)
	fmt.Printf(f, p...)
}

// Sprintf support named format
//
//	Sprintf("%(name)s is Type %(type)s", map[string]any{"name": "Gotext", "type": "struct"})
func Sprintf(format string, params map[string]any) string {
	f, p := parseSprintf(format, params)
	return fmt.Sprintf(f, p...)
}

func parseSprintf(format string, params map[string]any) (string, []any) {
	f, n := reformatSprintf(format)
	var p []any
	if len(n) > 0 {
		p = make([]any, len(n))
		for i, v := range n {
			p[i] = params[v]
		}
	}
	return f, p
}

func reformatSprintf(f string) (string, []string) {
	if !strings.Contains(f, "%(") {
		return f, []string{}
	}

	matches := sprintfTokens.FindAllStringSubmatchIndex(f, -1)
	var names []string
	var out strings.Builder
	offset := 0
	for _, match := range matches {
		if match[2] == -1 {
			continue
		}
		if names == nil {
			names = make([]string, 0, len(matches))
			out.Grow(len(f))
		}
		out.WriteString(f[offset : match[0]+1])
		names = append(names, f[match[2]:match[3]])
		offset = match[3] + 1
	}
	if names == nil {
		return f, []string{}
	}
	out.WriteString(f[offset:])
	return out.String(), names
}
