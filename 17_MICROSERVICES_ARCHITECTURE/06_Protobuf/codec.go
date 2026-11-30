package protobufdemo

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// EncodeVarintFrame প্রোটোবাফ-ধাঁচের compact varint + length-prefixed বাইনারি ফ্রেম এনকোড করে।
func EncodeVarintFrame(tag uint64, payload []byte) []byte {
	var buf bytes.Buffer
	tmp := make([]byte, binary.MaxVarintLen64)
	n := binary.PutUvarint(tmp, tag)
	buf.Write(tmp[:n])
	n = binary.PutUvarint(tmp, uint64(len(payload)))
	buf.Write(tmp[:n])
	buf.Write(payload)
	return buf.Bytes()
}

func DecodeVarintFrame(data []byte) (tag uint64, payload []byte, err error) {
	tag, n1 := binary.Uvarint(data)
	if n1 <= 0 {
		return 0, nil, errors.New("invalid tag varint")
	}
	length, n2 := binary.Uvarint(data[n1:])
	if n2 <= 0 || int(length) > len(data)-n1-n2 {
		return 0, nil, errors.New("invalid length")
	}
	start := n1 + n2
	return tag, data[start : start+int(length)], nil
}
