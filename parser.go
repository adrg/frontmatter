package frontmatter

import (
	"bufio"
	"bytes"
	"io"
)

type parser struct {
	reader *bufio.Reader
	output *bytes.Buffer

	read  int
	start int
	end   int
}

func newParser(r io.Reader) *parser {
	return &parser{
		reader: bufio.NewReader(r),
		output: bytes.NewBuffer(nil),
	}
}

func (p *parser) parse(v interface{}, formats []*Format,
	mustParse bool) ([]byte, error) {
	// If no formats are provided, use the default ones.
	if len(formats) == 0 {
		formats = defaultFormats()
	}

	// Detect format.
	f, err := p.detect(formats)
	if err != nil {
		return nil, err
	}

	// Extract front matter.
	found := f != nil
	if found {
		if found, err = p.extract(f, v); err != nil {
			return nil, err
		}
	}
	if mustParse && !found {
		return nil, ErrNotFound
	}

	// Read remaining data.
	if _, err := p.output.ReadFrom(p.reader); err != nil {
		return nil, err
	}

	return p.output.Bytes()[p.end:], nil
}

func (p *parser) detect(formats []*Format) (*Format, error) {
	for {
		read := p.read

		line, atEOF, err := p.readLine()
		if err != nil || atEOF {
			return nil, err
		}
		if len(line) == 0 {
			continue
		}

		for _, f := range formats {
			if f.Start == string(line) {
				if !f.UnmarshalDelims {
					read = p.read
				}

				p.start = read
				return f, nil
			}
		}

		return nil, nil
	}
}

func (p *parser) extract(f *Format, v interface{}) (bool, error) {
	for {
		read := p.read

		line, atEOF, err := p.readLine()
		if err != nil {
			return false, err
		}

	CheckLine:
		if string(line) != f.End {
			if atEOF {
				return false, err
			}
			continue
		}
		if f.RequiresNewLine {
			if line, atEOF, err = p.readLine(); err != nil {
				return false, err
			}
			if len(line) != 0 {
				goto CheckLine
			}
		}
		if f.UnmarshalDelims {
			read = p.read
		}

		if err := f.Unmarshal(p.output.Bytes()[p.start:read], v); err != nil {
			return false, err
		}

		p.end = p.read
		return true, nil
	}
}

func (p *parser) readLine() ([]byte, bool, error) {
	start := p.read
	for {
		// Copy each fragment straight into the output before the next
		// read reuses the reader's buffer. Delimiters span whole lines.
		fragment, err := p.reader.ReadSlice('\n')
		p.output.Write(fragment)
		p.read += len(fragment)
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil && err != io.EOF {
			return nil, false, err
		}
		return bytes.TrimSpace(p.output.Bytes()[start:]), err == io.EOF, nil
	}
}
