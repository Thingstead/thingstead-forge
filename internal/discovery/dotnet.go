package discovery

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

var packageID = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

// Parse literal Project/ItemGroup/PackageReference entries only. No MSBuild,
// XML directives, property substitution, imports or condition evaluation.
func readProject(data []byte, c *Component) bool {
	if !utf8.Valid(data) {
		return false
	}
	d := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	depth := 0
	seen, group := false, false
	var namespace string
	for {
		offset := d.InputOffset()
		token, err := d.Token()
		if err == io.EOF {
			return seen && depth == 0
		}
		if err != nil {
			return false
		}
		switch t := token.(type) {
		case xml.Directive:
			return false
		case xml.ProcInst:
			if offset != 0 || t.Target != "xml" {
				return false
			}
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) != 0 {
				return false
			}
		case xml.StartElement:
			depth++
			attrs := map[xml.Name]string{}
			for _, attr := range t.Attr {
				if _, duplicate := attrs[attr.Name]; duplicate {
					return false
				}
				attrs[attr.Name] = attr.Value
			}
			_, condition := attrs[xml.Name{Local: "Condition"}]
			if depth > 1 && depth != 3 && t.Name.Space == namespace && t.Name.Local == "PackageReference" {
				c.UnsupportedManager = true
			}
			switch depth {
			case 1:
				namespace = t.Name.Space
				if seen || t.Name.Local != "Project" || namespace != "" && namespace != "http://schemas.microsoft.com/developer/msbuild/2003" {
					return false
				}
				seen = true
			case 2:
				group = t.Name.Space == namespace && t.Name.Local == "ItemGroup" && !condition
			case 3:
				if t.Name.Space != namespace || t.Name.Local != "PackageReference" {
					continue
				}
				id := attrs[xml.Name{Local: "Include"}]
				if !group || condition || !packageID.MatchString(id) {
					c.UnsupportedManager = true
					continue
				}
				c.Managers = []string{"nuget"}
				switch strings.ToLower(id) {
				case "xunit", "xunit.v3":
					c.Tests = append(c.Tests, "xunit")
				case "nunit":
					c.Tests = append(c.Tests, "nunit")
				case "mstest", "mstest.testframework":
					c.Tests = append(c.Tests, "mstest")
				}
			}
		case xml.EndElement:
			depth--
		}
	}
}
