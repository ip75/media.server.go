package semantic

import (
	"strings"
	"unicode/utf8"
)

type ChunkOptions struct {
	ChunkSize  int
	Overlap    int
	Separators []string
}

func DefaultChunkOptions() ChunkOptions {
	return ChunkOptions{
		ChunkSize: 1500,
		Overlap:   150,
		Separators: []string{
			"\n\n",
			"\n",
			". ",
			"! ",
			"? ",
			"; ",
			", ",
			" ",
			"",
		},
	}
}

func SplitText(text string, opts ChunkOptions) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if opts.ChunkSize <= 0 {
		opts.ChunkSize = 1500
	}
	if opts.Overlap < 0 {
		opts.Overlap = 0
	}
	if opts.Overlap >= opts.ChunkSize {
		opts.Overlap = opts.ChunkSize / 5
	}
	if len(opts.Separators) == 0 {
		opts.Separators = DefaultChunkOptions().Separators
	}

	parts := splitRecursive(text, opts.Separators, opts.ChunkSize)
	return mergeWithOverlap(parts, opts.ChunkSize, opts.Overlap)
}

func splitRecursive(text string, seps []string, maxRunes int) []string {
	if runeLen(text) <= maxRunes {
		return []string{text}
	}

	sep, rest := pickSeparator(text, seps)
	if sep == "" {
		return splitByRunes(text, maxRunes)
	}

	pieces := strings.Split(text, sep)
	var out []string
	var buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		s := buf.String()
		buf.Reset()
		if runeLen(s) <= maxRunes {
			out = append(out, s)
			return
		}
		out = append(out, splitRecursive(s, rest, maxRunes)...)
	}

	for i, p := range pieces {
		part := p
		if i < len(pieces)-1 {
			part += sep
		}
		if strings.TrimSpace(part) == "" {
			continue
		}
		if runeLen(part) > maxRunes {
			flush()
			out = append(out, splitRecursive(part, rest, maxRunes)...)
			continue
		}
		if buf.Len() > 0 && runeLen(buf.String())+runeLen(part) > maxRunes {
			flush()
		}
		buf.WriteString(part)
	}
	flush()
	return out
}

func pickSeparator(text string, seps []string) (string, []string) {
	for i, sep := range seps {
		if sep == "" {
			return "", nil
		}
		if strings.Contains(text, sep) {
			return sep, seps[i+1:]
		}
	}
	return "", nil
}

func splitByRunes(text string, maxRunes int) []string {
	runes := []rune(text)
	out := make([]string, 0, (len(runes)/maxRunes)+1)
	for start := 0; start < len(runes); start += maxRunes {
		end := start + maxRunes
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, string(runes[start:end]))
	}
	return out
}

func mergeWithOverlap(parts []string, maxRunes, overlap int) []string {
	res := make([]string, 0, len(parts))
	var prev []rune

	for _, p := range parts {
		chunk := strings.TrimSpace(p)
		if chunk == "" {
			continue
		}

		if overlap > 0 && len(prev) > 0 {
			tail := string(prev)
			if !strings.HasPrefix(chunk, tail) {
				candidate := strings.TrimSpace(tail + " " + chunk)
				if runeLen(candidate) <= maxRunes+overlap {
					chunk = candidate
				}
			}
		}

		res = append(res, chunk)

		r := []rune(chunk)
		if overlap > 0 && len(r) > overlap {
			prev = append([]rune(nil), r[len(r)-overlap:]...)
		} else {
			prev = append([]rune(nil), r...)
		}
	}
	return res
}

func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}
