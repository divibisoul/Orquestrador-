package supergpu

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
)

// pinNativeBytes supplies the same bounded source integrity gate to native
// recovery mechanisms, while retaining their distinct identity/error contracts.
func pinNativeBytes(path, want string, limit int64, code string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New(code)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return nil, errors.New(code)
	}
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New(code)
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != want {
		return nil, errors.New(code)
	}
	return b, nil
}

// nativeBoundedOutput limits collected subprocess output before decoding.
type nativeBoundedOutput struct {
	b     bytes.Buffer
	limit int
}

func (o *nativeBoundedOutput) Write(p []byte) (int, error) {
	if len(p) > o.limit-o.b.Len() {
		return 0, errors.New("NATIVE_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
