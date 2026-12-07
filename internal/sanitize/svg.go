// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sanitize

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// svgAllowedElements is SPEC §12.5's exact element whitelist. Anything else
// — including <script> and <foreignObject>, which are deliberately absent
// — is dropped along with its whole subtree.
var svgAllowedElements = map[string]bool{
	"svg": true, "g": true, "path": true, "circle": true, "rect": true,
	"ellipse": true, "line": true, "polyline": true, "polygon": true,
	"defs": true, "linearGradient": true, "radialGradient": true, "stop": true, "title": true,
}

const xlinkNS = "http://www.w3.org/1999/xlink"

// SVG sanitizes an uploaded SVG icon per SPEC §12.5: only whitelisted
// elements survive (with their text content); on every surviving element,
// `on*` attributes are dropped, `href`/`xlink:href` are dropped unless the
// value is an internal `#id` reference, and `style` is dropped whenever it
// contains `url(`. Comments, processing instructions and DOCTYPE/entity
// declarations are always dropped. Returns an error for malformed XML or
// input that has no surviving content (e.g. no <svg> element at all).
//
// This never trusts the input's declared encoding or DOCTYPE: Go's
// encoding/xml decoder in its default strict mode does not expand custom
// entities, so a crafted DOCTYPE cannot smuggle content past the whitelist
// below (no XXE/entity-expansion surface).
func SVG(input []byte) ([]byte, error) {
	dec := xml.NewDecoder(bytes.NewReader(input))
	var out bytes.Buffer
	var stack []string
	skipDepth := 0

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("sanitize: parse svg: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if skipDepth > 0 {
				skipDepth++
				continue
			}
			if !svgAllowedElements[t.Name.Local] {
				skipDepth = 1
				continue
			}
			stack = append(stack, t.Name.Local)
			writeStartTag(&out, t)
		case xml.EndElement:
			if skipDepth > 0 {
				skipDepth--
				continue
			}
			if len(stack) == 0 {
				continue
			}
			stack = stack[:len(stack)-1]
			out.WriteString("</" + t.Name.Local + ">")
		case xml.CharData:
			if skipDepth > 0 || len(stack) == 0 {
				continue
			}
			_ = xml.EscapeText(&out, t)
		// xml.Comment, xml.ProcInst, xml.Directive are all dropped — none
		// of them are needed to render an icon, and re-emitting a DOCTYPE
		// or processing instruction has no upside.
		default:
			continue
		}
	}

	if out.Len() == 0 {
		return nil, fmt.Errorf("sanitize: svg has no surviving whitelisted content")
	}
	return out.Bytes(), nil
}

func writeStartTag(out *bytes.Buffer, t xml.StartElement) {
	out.WriteString("<" + t.Name.Local)
	for _, a := range t.Attr {
		name := attrName(a.Name)
		if !svgAttrAllowed(name, a.Value) {
			continue
		}
		out.WriteByte(' ')
		out.WriteString(name)
		out.WriteString(`="`)
		_ = xml.EscapeText(out, []byte(a.Value))
		out.WriteString(`"`)
	}
	out.WriteString(">")
}

// attrName reconstructs the conventional wire-format name (xlink:href,
// xmlns:xlink, …) for an attribute the decoder resolved into a namespace
// URI + local name. Unrecognized namespaces fall back to the local name —
// simple icon SVGs don't use any namespace besides SVG's own and xlink's.
func attrName(n xml.Name) string {
	switch n.Space {
	case "", "http://www.w3.org/2000/svg":
		return n.Local
	case xlinkNS:
		return "xlink:" + n.Local
	case "xmlns":
		return "xmlns:" + n.Local
	default:
		return n.Local
	}
}

// svgAttrAllowed implements the three attribute rules from SPEC §12.5.
// Everything not explicitly rejected here is kept — the spec names only
// these removals, not a positive attribute whitelist.
func svgAttrAllowed(name, value string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "on") {
		return false
	}
	if lower == "href" || lower == "xlink:href" {
		return strings.HasPrefix(value, "#")
	}
	if lower == "style" && strings.Contains(strings.ToLower(value), "url(") {
		return false
	}
	return true
}
