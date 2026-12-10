package swt

type IPayload interface {
	Encode() []byte
	Decode([]byte) error
	// SignKey returns a nonempty key from trusted configuration, available before Decode.
	SignKey() []byte
}
