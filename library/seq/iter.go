package seq

import "iter"

func Map[TKey, TValue, RKey, RValue any](
	seq iter.Seq2[TKey, TValue],
	mapping func(TKey, TValue) (RKey, RValue),
) iter.Seq2[RKey, RValue] {
	return func(yield func(RKey, RValue) bool) {
		for i, value := range seq {
			if !yield(mapping(i, value)) {
				break
			}
		}
	}
}

func First(s iter.Seq2[int, string]) string {
	for _, value := range s {
		return value
	}

	return ""
}

func Split(input string, separator rune) iter.Seq[string] {
	return func(yield func(string) bool) {
		start := 0

		for i, r := range input {
			if r == separator {
				if !yield(input[start:i]) {
					return
				}
				start = i + 1
			}
		}

		if start <= len(input) {
			yield(input[start:])
		}
	}
}
