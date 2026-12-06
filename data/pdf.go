package data

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// pdfText reads the text of a PDF (ISO 32000-1): the pages in the order of the page tree, the strings their content
// streams show (Tj, TJ, ' and ") mapped through each font's ToUnicode CMap (section 9.10.3). It reads what the
// archived sources need: objects not in object streams, streams with no filter or FlateDecode, fonts with a
// ToUnicode CMap; anything else is an error, so a source the build cannot read fails it instead of passing unread.
func pdfText(b []byte) (string, error) {
	objs := map[int][]byte{}
	for _, m := range pdfObject.FindAllSubmatchIndex(b, -1) {
		n, _ := strconv.Atoi(string(b[m[2]:m[3]]))
		end := bytes.Index(b[m[1]:], []byte("endobj"))
		if end < 0 {
			return "", fmt.Errorf("object %d has no endobj", n)
		}
		objs[n] = b[m[1] : m[1]+end]
	}
	if bytes.Contains(b, []byte("/ObjStm")) {
		return "", errors.New("object streams are not read")
	}
	root := pdfRef.FindSubmatch(pdfTrailerRoot.Find(b))
	if root == nil {
		return "", errors.New("no /Root in the trailer")
	}
	catalog := objs[atoi(root[1])]
	pages := pdfDictRef(catalog, "Pages")
	var out strings.Builder
	if err := pdfPages(objs, pages, &out, 0); err != nil {
		return "", err
	}
	return out.String(), nil
}

var (
	pdfObject      = regexp.MustCompile(`(?m)(?:^|[\r\n])(\d+) 0 obj\b`)
	pdfRef         = regexp.MustCompile(`(\d+) 0 R`)
	pdfTrailerRoot = regexp.MustCompile(`/Root \d+ 0 R`)
)

func atoi(b []byte) int {
	n, _ := strconv.Atoi(string(b))
	return n
}

func pdfDictRef(dict []byte, key string) int {
	m := regexp.MustCompile(`/` + key + `\s*(\d+) 0 R`).FindSubmatch(dict)
	if m == nil {
		return -1
	}
	return atoi(m[1])
}

func pdfPages(objs map[int][]byte, n int, out *strings.Builder, depth int) error {
	o, ok := objs[n]
	if !ok || depth > 32 {
		return fmt.Errorf("page tree node %d missing", n)
	}
	dict := pdfDict(o)
	if bytes.Contains(dict, []byte("/Type /Pages")) || bytes.Contains(dict, []byte("/Type/Pages")) {
		kids := regexp.MustCompile(`/Kids\s*\[([^\]]*)\]`).FindSubmatch(dict)
		if kids == nil {
			return fmt.Errorf("pages node %d has no kids", n)
		}
		for _, k := range pdfRef.FindAllSubmatch(kids[1], -1) {
			if err := pdfPages(objs, atoi(k[1]), out, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	fonts, err := pdfFonts(objs, dict)
	if err != nil {
		return fmt.Errorf("page %d: %w", n, err)
	}
	var contents []int
	if m := regexp.MustCompile(`/Contents\s*\[([^\]]*)\]`).FindSubmatch(dict); m != nil {
		for _, k := range pdfRef.FindAllSubmatch(m[1], -1) {
			contents = append(contents, atoi(k[1]))
		}
	} else if c := pdfDictRef(dict, "Contents"); c >= 0 {
		contents = append(contents, c)
	}
	for _, c := range contents {
		s, err := pdfStream(objs[c])
		if err != nil {
			return fmt.Errorf("content %d: %w", c, err)
		}
		if err := pdfShow(s, fonts, out); err != nil {
			return fmt.Errorf("content %d: %w", c, err)
		}
		out.WriteByte('\n')
	}
	return nil
}

func pdfDict(o []byte) []byte {
	if i := bytes.Index(o, []byte("stream")); i >= 0 {
		return o[:i]
	}
	return o
}

func pdfStream(o []byte) ([]byte, error) {
	i := bytes.Index(o, []byte("stream"))
	if i < 0 {
		return nil, errors.New("not a stream")
	}
	body := o[i+len("stream"):]
	body = bytes.TrimPrefix(bytes.TrimPrefix(body, []byte("\r")), []byte("\n"))
	if j := bytes.LastIndex(body, []byte("endstream")); j >= 0 {
		body = body[:j]
	}
	dict := o[:i]
	switch {
	case bytes.Contains(dict, []byte("/FlateDecode")):
		r, err := zlib.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(r)
	case bytes.Contains(dict, []byte("/Filter")):
		return nil, fmt.Errorf("filter not read: %s", dict)
	}
	return body, nil
}

type pdfCMap struct {
	width int
	codes map[uint32]string
}

func pdfFonts(objs map[int][]byte, page []byte) (map[string]pdfCMap, error) {
	m := regexp.MustCompile(`/Font\s*<<((?:[^<>]|<<[^<>]*>>)*)>>`).FindSubmatch(page)
	var fontDict []byte
	if m != nil {
		fontDict = m[1]
	} else if r := pdfDictRef(page, "Font"); r >= 0 {
		fontDict = objs[r]
	} else if r := pdfDictRef(page, "Resources"); r >= 0 {
		return pdfFonts(objs, objs[r])
	}
	fonts := map[string]pdfCMap{}
	for _, f := range regexp.MustCompile(`/([^\s/<>\[\]()]+)\s*(\d+) 0 R`).FindAllSubmatch(fontDict, -1) {
		tu := pdfDictRef(objs[atoi(f[2])], "ToUnicode")
		if tu < 0 {
			return nil, fmt.Errorf("font %s has no ToUnicode", f[1])
		}
		s, err := pdfStream(objs[tu])
		if err != nil {
			return nil, err
		}
		fonts[string(f[1])] = pdfParseCMap(s)
	}
	return fonts, nil
}

func pdfParseCMap(s []byte) pdfCMap {
	c := pdfCMap{width: 1, codes: map[uint32]string{}}
	hex := regexp.MustCompile(`<([0-9A-Fa-f]*)>`)
	if r := regexp.MustCompile(`begincodespacerange\s*<([0-9A-Fa-f]+)>`).FindSubmatch(s); r != nil {
		c.width = len(r[1]) / 2
	}
	for _, sec := range regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`).FindAllSubmatch(s, -1) {
		h := hex.FindAllSubmatch(sec[1], -1)
		for i := 0; i+1 < len(h); i += 2 {
			c.codes[pdfHex(h[i][1])] = pdfUTF16(h[i+1][1])
		}
	}
	line := regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(<[0-9A-Fa-f]+>|\[[^\]]*\])`)
	for _, sec := range regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`).FindAllSubmatch(s, -1) {
		for _, l := range line.FindAllSubmatch(sec[1], -1) {
			lo, hi := pdfHex(l[1]), pdfHex(l[2])
			if l[3][0] == '[' {
				for i, d := range hex.FindAllSubmatch(l[3], -1) {
					c.codes[lo+uint32(i)] = pdfUTF16(d[1])
				}
				continue
			}
			dst := []rune(pdfUTF16(l[3][1 : len(l[3])-1]))
			for code := lo; code <= hi && len(dst) > 0; code++ {
				c.codes[code] = string(dst)
				dst[len(dst)-1]++
			}
		}
	}
	return c
}

func pdfHex(h []byte) uint32 {
	n, _ := strconv.ParseUint(string(h), 16, 32)
	return uint32(n)
}

func nibble(c byte) byte {
	switch {
	case c >= 'a':
		return c - 'a' + 10
	case c >= 'A':
		return c - 'A' + 10
	}
	return c - '0'
}

func pdfUTF16(h []byte) string {
	var u []uint16
	for i := 0; i+4 <= len(h); i += 4 {
		var v uint16
		for _, c := range h[i : i+4] {
			v = v<<4 | uint16(nibble(c))
		}
		u = append(u, v)
	}
	return string(utf16.Decode(u))
}

func pdfShow(s []byte, fonts map[string]pdfCMap, out *strings.Builder) error {
	var font pdfCMap
	var operands [][]byte
	show := func(str []byte) {
		for i := 0; i+font.width <= len(str); i += font.width {
			var code uint32
			for _, c := range str[i : i+font.width] {
				code = code<<8 | uint32(c)
			}
			out.WriteString(font.codes[code])
		}
	}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '%':
			for i < len(s) && s[i] != '\n' && s[i] != '\r' {
				i++
			}
		case c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\f' || c == 0:
			i++
		case c == '(':
			str, n := pdfLiteral(s[i:])
			operands = append(operands, append([]byte{'('}, str...))
			i += n
		case c == '<' && i+1 < len(s) && s[i+1] == '<':
			j := bytes.Index(s[i:], []byte(">>"))
			if j < 0 {
				return errors.New("unterminated dictionary")
			}
			i += j + 2
		case c == '<':
			j := bytes.IndexByte(s[i:], '>')
			if j < 0 {
				return errors.New("unterminated hex string")
			}
			h := bytes.Map(func(r rune) rune {
				if strings.ContainsRune("0123456789abcdefABCDEF", r) {
					return r
				}
				return -1
			}, s[i+1:i+j])
			if len(h)%2 == 1 {
				h = append(h, '0')
			}
			str := make([]byte, len(h)/2)
			for k := range str {
				str[k] = nibble(h[2*k])<<4 | nibble(h[2*k+1])
			}
			operands = append(operands, append([]byte{'('}, str...))
			i += j + 1
		case c == '[' || c == ']':
			operands = append(operands, []byte{c})
			i++
		default:
			j := i + 1
			for j < len(s) && !strings.ContainsRune(" \n\r\t\f\x00()<>[]/%", rune(s[j])) {
				j++
			}
			tok := s[i:j]
			i = j
			if c == '/' || c == '-' || c == '+' || c == '.' || (c >= '0' && c <= '9') {
				operands = append(operands, tok)
				continue
			}
			switch string(tok) {
			case "Tf":
				for k := len(operands) - 1; k >= 0; k-- {
					if operands[k][0] == '/' {
						f, ok := fonts[string(operands[k][1:])]
						if !ok {
							return fmt.Errorf("font %s not in the page's resources", operands[k])
						}
						font = f
						break
					}
				}
			case "Tj", "TJ", "'", "\"":
				for _, o := range operands {
					if o[0] == '(' {
						show(o[1:])
					}
				}
			case "ET":
				out.WriteByte('\n')
			}
			operands = operands[:0]
		}
	}
	return nil
}

// pdfLiteral reads a literal string at the start of s (section 7.3.4.2): its bytes and the length it takes.
func pdfLiteral(s []byte) ([]byte, int) {
	var b []byte
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			i++
			switch e := s[i]; e {
			case 'n':
				b = append(b, '\n')
			case 'r':
				b = append(b, '\r')
			case 't':
				b = append(b, '\t')
			case 'b':
				b = append(b, '\b')
			case 'f':
				b = append(b, '\f')
			case '\r', '\n':
			default:
				if e >= '0' && e <= '7' {
					n := 0
					k := 0
					for ; k < 3 && i+k < len(s) && s[i+k] >= '0' && s[i+k] <= '7'; k++ {
						n = n*8 + int(s[i+k]-'0')
					}
					b = append(b, byte(n))
					i += k - 1
				} else {
					b = append(b, e)
				}
			}
		case c == '(':
			if depth > 0 {
				b = append(b, c)
			}
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return b, i + 1
			}
			b = append(b, c)
		default:
			b = append(b, c)
		}
	}
	return b, len(s)
}
