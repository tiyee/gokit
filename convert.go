package gokit

// ToValue returns the value pointed to by v, or missing if v is nil.
func ToValue[T any](v *T, missing T) T {
	if v == nil {
		return missing
	}
	return *v
}

// ToPtr returns a pointer to a copy of v.
func ToPtr[T any](v T) *T {
	return new(v)
}
