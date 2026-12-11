package a

type T struct {
	A int
	B int
}

type U struct {
	C int
	D int
	E T
}

var (
	multiple = T{A: 1, B: 2} // want `put each struct field on its own line`

	braceLine = T{A: 1, // want `put each struct field on its own line`
		B: 2}

	nested = U{C: 1, D: 2, E: T{A: 3, B: 4}} // want `put each struct field on its own line` `put each struct field on its own line`

	oneFieldPerLine = T{
		A: 1,
		B: 2,
	}
	singleField = T{A: 1}
	positional  = T{1, 2}
	slice       = []int{1, 2}
	mapKeys     = map[string]int{ka: 1, kb: 2}
)

const (
	ka = "a"
	kb = "b"
)
