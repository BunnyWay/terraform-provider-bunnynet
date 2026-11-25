// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package utils

import (
	"slices"
	"strings"
)

func SliceDiff[T comparable](s1 []T, s2 []T) []T {
	diff := make([]T, 0)

	for _, v1 := range s1 {
		found := slices.Contains(s2, v1)
		if !found {
			diff = append(diff, v1)
		}
	}

	return diff
}

func MapInvert[k comparable, v comparable](m map[k]v) map[v]k {
	result := make(map[v]k, len(m))
	for key, value := range m {
		result[value] = key
	}
	return result
}

func MapLowerKey[v comparable](m map[string]v) map[string]v {
	result := make(map[string]v, len(m))
	for key, value := range m {
		result[strings.ToLower(key)] = value
	}
	return result
}
