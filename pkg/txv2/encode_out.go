package txv2

// OutputEncoding is the canonical output bytes used by identifiers and
// authorization preimages. It is the same encoding Marshal writes.
func OutputEncoding(out *Output) ([]byte, error) {
	return appendOutput(nil, out)
}
