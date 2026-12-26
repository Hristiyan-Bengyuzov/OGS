package eventhub

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const maxPartBytes = 5000

func split(payload []byte) []string {
	total := max(1, (len(payload)+maxPartBytes-1)/maxPartBytes)
	parts := make([]string, total)
	for i := range parts {
		chunk := payload[i*maxPartBytes : min((i+1)*maxPartBytes, len(payload))]
		parts[i] = fmt.Sprintf("%d/%d:%s", i+1, total, base64.StdEncoding.EncodeToString(chunk))
	}
	return parts
}

type assembler struct {
	payload []byte
	next    int
}

func (a *assembler) add(part string) (payload []byte, complete bool, err error) {
	number, total, chunk, err := parsePart(part)
	if err != nil {
		return nil, false, err
	}
	if number == 1 {
		a.payload, a.next = nil, 1
	}
	if number != a.next {
		return nil, false, fmt.Errorf("got part %d of %d, expected part %d", number, total, a.next)
	}
	a.payload = append(a.payload, chunk...)
	a.next++
	if number < total {
		return nil, false, nil
	}
	payload = a.payload
	a.payload, a.next = nil, 0
	return payload, true, nil
}

func parsePart(part string) (number, total int, chunk []byte, err error) {
	header, encoded, ok := strings.Cut(part, ":")
	first, second, okHeader := strings.Cut(header, "/")
	if !ok || !okHeader {
		return 0, 0, nil, errors.New("part has no header")
	}
	if number, err = strconv.Atoi(first); err != nil {
		return 0, 0, nil, fmt.Errorf("part number: %w", err)
	}
	if total, err = strconv.Atoi(second); err != nil {
		return 0, 0, nil, fmt.Errorf("part count: %w", err)
	}
	if number < 1 || number > total {
		return 0, 0, nil, fmt.Errorf("part %d of %d does not exist", number, total)
	}
	if chunk, err = base64.StdEncoding.DecodeString(encoded); err != nil {
		return 0, 0, nil, fmt.Errorf("part data: %w", err)
	}
	return number, total, chunk, nil
}
