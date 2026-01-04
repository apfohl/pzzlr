package task

type (
	Part  func() string
	Parts []Part
)
