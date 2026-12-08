package bald

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

var alphabet = []rune(" \t\n:;()[]\"\\#/*-.,@$%&!?abcXYZ019eE+_é日😀\u00a0\u2028\x00\x7f")

func randString(r *rand.Rand) string {
	n := r.Intn(8)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteRune(alphabet[r.Intn(len(alphabet))])
	}
	return sb.String()
}

func randValue(r *rand.Rand, depth int) any {
	k := r.Intn(8)
	if depth > 4 && k >= 6 {
		k = r.Intn(6)
	}
	switch k {
	case 0:
		return nil
	case 1:
		return r.Intn(2) == 0
	case 2:
		return float64(r.Intn(1000)) / 8
	case 3, 4, 5:
		return randString(r)
	case 6:
		n := r.Intn(4)
		a := make([]any, n)
		for i := range a {
			a[i] = randValue(r, depth+1)
		}
		return a
	}
	n := r.Intn(4)
	m := make(map[string]any, n)
	for i := 0; i < n; i++ {
		m[randString(r)] = randValue(r, depth+1)
	}
	return m
}

func TestRandomRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 30000; i++ {
		in := randValue(r, 0)
		for _, indent := range []int{0, 3} {
			b, err := MarshalIndent(in, indent)
			if err != nil {
				t.Fatal(err)
			}
			var out any
			if err := Unmarshal(b, &out); err != nil {
				js, _ := json.Marshal(in)
				t.Fatalf("%v\n%s\n%s", err, js, b)
			}
			if !reflect.DeepEqual(in, out) {
				js, _ := json.Marshal(in)
				t.Fatalf("mismatch\n%s\n%s\n%#v", js, b, out)
			}
		}
	}
}
