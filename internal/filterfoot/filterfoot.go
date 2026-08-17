package filterfoot
import "encoding/binary"
type Footer struct { FilterOffset, FilterLen uint64 }
func Encode(f Footer) []byte {
	b := make([]byte, 16)
	binary.LittleEndian.PutUint64(b[0:8], f.FilterLen)
	binary.LittleEndian.PutUint64(b[8:16], f.FilterOffset)
	return b
}
func Decode(b []byte) Footer {
	return Footer{
		FilterOffset: binary.LittleEndian.Uint64(b[0:8]),
		FilterLen:    binary.LittleEndian.Uint64(b[8:16]),
	}
}
