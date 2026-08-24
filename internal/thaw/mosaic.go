package thaw

import (
	"fmt"
	"strconv"
	"strings"
)

type Rec struct {
	Title, Body string
	Tags        []string
}

func Sample() Rec {
	return Rec{Title: "frostline-sample", Body: "segment=FL01-12 depth=0.5 epoch=4", Tags: []string{"thaw"}}
}

func Seed() []Rec {
	return []Rec{
		Sample(),
		{Title: "frostline-seed-b", Body: "segment=FL01-12 depth=0.5 epoch=4 b", Tags: []string{"thaw"}},
	}
}

func Steps() []string { return []string{"validate", "dispatch", "commit", "export"} }

func Enforce(title, body string, tags []string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("Segment title required")
	}
	if strings.TrimSpace(body) == "" {
		return fmt.Errorf("Segment body required")
	}
	if len(tags) == 0 {
		return fmt.Errorf("Segment tag required")
	}
	return nil
}

func AfterWrite(getMin func() (string, error), setMin func(string) error, body string) error {
	n := epochOf(body)
	if n < 0 {
		return fmt.Errorf("epoch missing in %q", body)
	}
	cur, err := getMin()
	if err == nil && strings.TrimSpace(cur) != "" {
		old, conv := strconv.Atoi(strings.TrimSpace(cur))
		if conv == nil && n < old {
			return fmt.Errorf("epoch %d < committed %d", n, old)
		}
	}
	return setMin(strconv.Itoa(n))
}

func epochOf(body string) int {
	for _, part := range strings.Fields(body) {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if k == "epoch" || k == "locked" || k == "bay" {
			n, err := strconv.Atoi(v)
			if err == nil {
				return n
			}
		}
	}
	return -1
}
