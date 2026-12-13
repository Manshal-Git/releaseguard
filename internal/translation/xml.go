package translation

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

func (group *resources) readXML(data []byte, filename string) error {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var document resourceDocument
	if err := readDocument(decoder, &document); err != nil {
		return err
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch token := token.(type) {
		case xml.Comment, xml.ProcInst:
		case xml.CharData:
			if len(bytes.TrimSpace(token)) != 0 {
				return fmt.Errorf("text after resources element")
			}
		default:
			return fmt.Errorf("unexpected content after resources element")
		}
	}

	for _, item := range document.Entries {
		typed := item.XMLName.Local == "item" && item.Type == "string"
		if item.XMLName.Local != "string" && !typed {
			continue
		}
		if strings.TrimSpace(item.Name) == "" {
			return fmt.Errorf("string definition missing name")
		}
		if previous, exists := group.entries[item.Name]; exists {
			return fmt.Errorf("duplicate string %q, previously defined in %s", item.Name, previous.path)
		}
		group.entries[item.Name] = definition{
			path:         filename,
			excluded:     typed || len(item.Children) != 0 || isAlias(item.Value),
			translatable: item.Translatable != "false",
		}
	}
	return nil
}

func readDocument(decoder *xml.Decoder, document *resourceDocument) error {
	for {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		switch token := token.(type) {
		case xml.StartElement:
			return decoder.DecodeElement(document, &token)
		case xml.Comment, xml.ProcInst, xml.Directive:
		case xml.CharData:
			if len(bytes.TrimSpace(token)) != 0 {
				return fmt.Errorf("text before resources element")
			}
		default:
			return fmt.Errorf("unexpected content before resources element")
		}
	}
}

type resourceDocument struct {
	XMLName xml.Name        `xml:"resources"`
	Entries []resourceEntry `xml:",any"`
}

type resourceEntry struct {
	XMLName      xml.Name
	Name         string     `xml:"name,attr"`
	Type         string     `xml:"type,attr"`
	Translatable string     `xml:"translatable,attr"`
	Value        string     `xml:",chardata"`
	Children     []struct{} `xml:",any"`
}

func isAlias(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(value, "@") && (strings.Contains(value, "/") || value == "@null" || value == "@empty")
}
