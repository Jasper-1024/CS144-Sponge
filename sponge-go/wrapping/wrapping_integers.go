package wrapping

import "fmt"

// WrappingInt32 represents a 32-bit integer, expressed relative to an arbitrary
// initial sequence number (ISN). This is used to express TCP sequence numbers (seqno)
// and acknowledgment numbers (ackno).
type WrappingInt32 struct {
	rawValue uint32 // The raw 32-bit stored integer
}

// NewWrappingInt32 creates a new WrappingInt32 from a raw 32-bit unsigned integer
func NewWrappingInt32(rawValue uint32) WrappingInt32 {
	return WrappingInt32{rawValue: rawValue}
}

// RawValue returns the raw stored value
func (w WrappingInt32) RawValue() uint32 {
	return w.rawValue
}

// Add returns the point b steps past w
func (w WrappingInt32) Add(b uint32) WrappingInt32 {
	return WrappingInt32{rawValue: w.rawValue + b}
}

// Sub returns the point b steps before w
func (w WrappingInt32) Sub(b uint32) WrappingInt32 {
	return w.Add(^b + 1) // -b in two's complement
}

// Offset returns the offset of other relative to w
// Returns the number of increments needed to get from w to other
func (w WrappingInt32) Offset(other WrappingInt32) int32 {
	return int32(other.rawValue - w.rawValue)
}

// Equal returns whether two WrappingInt32 values are equal
func (w WrappingInt32) Equal(other WrappingInt32) bool {
	return w.rawValue == other.rawValue
}

// String returns a string representation of the WrappingInt32
func (w WrappingInt32) String() string {
	return fmt.Sprintf("%d", w.rawValue)
}

// Wrap transforms a 64-bit absolute sequence number (zero-indexed) into a 32-bit
// relative sequence number.
//
// Parameters:
//   - n: the absolute sequence number
//   - isn: the initial sequence number
//
// Returns: the relative sequence number
//
// TODO: Your code here
//
// Hint: Use modulo arithmetic to wrap the 64-bit value into 32 bits
// The result should be: (n + isn.rawValue) mod 2^32
func Wrap(n uint64, isn WrappingInt32) WrappingInt32 {
	panic("not implemented")
}

// Unwrap transforms a 32-bit relative sequence number into a 64-bit absolute
// sequence number (zero-indexed).
//
// Parameters:
//   - n: The relative sequence number
//   - isn: The initial sequence number
//   - checkpoint: A recent absolute sequence number
//
// Returns: the absolute sequence number that wraps to n and is closest to checkpoint
//
// Note: Each of the two streams of the TCP connection has its own ISN. One stream
// runs from the local TCPSender to the remote TCPReceiver and has one ISN,
// and the other stream runs from the remote TCPSender to the local TCPReceiver and
// has a different ISN.
//
// TODO: Your code here
//
// Steps:
// 1. Calculate the offset within a 32-bit window: offset = (n.rawValue - isn.rawValue)
// 2. If offset > checkpoint, no wrapping has occurred yet, return offset
// 3. Otherwise, find which 32-bit window the checkpoint is in
// 4. Return the absolute sequence number closest to checkpoint
//
// Hint: There are multiple possible absolute sequence numbers that could wrap to n.
// You need to find the one closest to checkpoint. Consider using 2^31 (half of 32-bit space)
// to help with the rounding.
func Unwrap(n WrappingInt32, isn WrappingInt32, checkpoint uint64) uint64 {
	panic("not implemented")
}
