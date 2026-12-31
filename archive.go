package tlog

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

const magic = "TLOG\x01\r\n\x1a"
const blockSize = 64 << 10

// DefaultLimit is the archive expansion limit in bytes for the CLI.
const DefaultLimit int64 = 8 << 30

var (
	ErrArchive = errors.New("invalid, truncated or unsupported TLOG archive")
	ErrLimit   = errors.New("resource limit exceeded")
)

func write(w io.Writer, p []byte) error {
	n, err := w.Write(p)
	if err == nil && n != len(p) {
		return io.ErrShortWrite
	}
	return err
}

// Pack writes a deterministic sequence of independent literal or DEFLATE blocks.
func Pack(ctx context.Context, w io.Writer, r io.Reader) error {
	if err := write(w, []byte(magic)); err != nil {
		return err
	}
	raw := make([]byte, blockSize)
	var buf bytes.Buffer
	enc, _ := flate.NewWriter(&buf, flate.BestSpeed)
	sum := crc32.NewIEEE()
	var h [13]byte
	var total uint64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.ReadFull(r, raw)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return err
		}
		if n == 0 {
			break
		}
		p := raw[:n]
		total += uint64(n)
		sum.Write(p)
		buf.Reset()
		enc.Reset(&buf)
		if _, e := enc.Write(p); e != nil {
			return e
		}
		if e := enc.Close(); e != nil {
			return e
		}
		h[0] = 1
		payload := p
		if buf.Len() < n {
			h[0] = 2
			payload = buf.Bytes()
		}
		binary.LittleEndian.PutUint32(h[1:], uint32(n))
		binary.LittleEndian.PutUint32(h[5:], uint32(len(payload)))
		binary.LittleEndian.PutUint32(h[9:], crc32.ChecksumIEEE(p))
		if e := write(w, h[:]); e != nil {
			return e
		}
		if e := write(w, payload); e != nil {
			return e
		}
		if err == io.ErrUnexpectedEOF {
			break
		}
	}
	h[0] = 0
	binary.LittleEndian.PutUint64(h[1:], total)
	binary.LittleEndian.PutUint32(h[9:], sum.Sum32())
	return write(w, h[:])
}

// Unpack checks every block before writing. The output can contain a verified
// prefix on error. A nonpositive limit accepts only an empty archive.
func Unpack(ctx context.Context, w io.Writer, r io.Reader, limit int64) error {
	var h [13]byte
	if _, e := io.ReadFull(r, h[:len(magic)]); e != nil || string(h[:len(magic)]) != magic {
		return ErrArchive
	}
	payload := make([]byte, blockSize)
	raw := make([]byte, blockSize+1)
	sum := crc32.NewIEEE()
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, e := io.ReadFull(r, h[:]); e != nil {
			return ErrArchive
		}
		checksum := binary.LittleEndian.Uint32(h[9:])
		if h[0] == 0 {
			if binary.LittleEndian.Uint64(h[1:]) != uint64(total) || checksum != sum.Sum32() {
				return ErrArchive
			}
			if _, err := io.ReadFull(r, h[:1]); err != io.EOF {
				return ErrArchive
			}
			return nil
		}
		n, m := binary.LittleEndian.Uint32(h[1:]), binary.LittleEndian.Uint32(h[5:])
		if n == 0 || n > blockSize || m == 0 || m > n {
			return ErrArchive
		}
		if int64(n) > limit-total {
			return ErrLimit
		}
		if _, e := io.ReadFull(r, payload[:m]); e != nil {
			return ErrArchive
		}
		p := payload[:m]
		switch h[0] {
		case 1:
			if m != n {
				return ErrArchive
			}
		case 2:
			src := bytes.NewReader(p)
			dec := flate.NewReader(src)
			size, e := io.ReadFull(dec, raw[:n+1])
			closeErr := dec.Close()
			if size != int(n) || e != io.ErrUnexpectedEOF || closeErr != nil || src.Len() != 0 {
				return ErrArchive
			}
			p = raw[:n]
		default:
			return ErrArchive
		}
		if crc32.ChecksumIEEE(p) != checksum {
			return ErrArchive
		}
		sum.Write(p)
		total += int64(n)
		if err := write(w, p); err != nil {
			return err
		}
	}
}
