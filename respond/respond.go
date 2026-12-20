package respond

import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"errors"
	"io"
	"net"

	"github.com/bdlm/log"
	"github.com/tidwall/gjson"

	"github.com/FreifunkBremen/yanic/data"
)

const (
	// default multicast group used by announced
	MulticastAddressDefault = "ff05:0:0:0:0:0:2:1001"

	// default udp port used by announced
	PortDefault = 1001

	// maximum receivable size
	MaxDataGramSize = 8192
)

// Response of the respond request
type Response struct {
	Address *net.UDPAddr
	Raw     []byte
}

func NewRespone(res *data.ResponseData, addr *net.UDPAddr) (*Response, error) {
	buf := new(bytes.Buffer)
	flater, err := flate.NewWriter(buf, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := flater.Close(); err != nil {
			log.WithError(err).Error("failed to close compression")
		}
	}()

	if err = json.NewEncoder(flater).Encode(res); err != nil {
		return nil, err
	}

	err = flater.Flush()

	return &Response{
		Raw:     buf.Bytes(),
		Address: addr,
	}, err
}

// MaxEntpackt: hoechste Groesse einer entpackten Antwort (Neanderfunk)
const MaxEntpackt = 1 << 20

var errZuGross = errors.New("entpackte Antwort groesser als 1 MiB, verworfen")

func (res *Response) parse(customFields []CustomFieldConfig) (*data.ResponseData, error) {
	// Deflate
	deflater := flate.NewReader(bytes.NewReader(res.Raw))
	defer func() {
		if err := deflater.Close(); err != nil {
			log.WithError(err).Error("failed to close uncompression")
		}
	}()
	// Neanderfunk: entpackt hoechstens MaxEntpackt Byte. Ohne Grenze wurden
	// aus einem 8-KB-Paket 8 MB (Pruefung 20.12.2026); echte Antworten
	// liegen weit unter 100 KB.
	jsonData, err := io.ReadAll(io.LimitReader(deflater, MaxEntpackt+1))
	if err != nil && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	if len(jsonData) > MaxEntpackt {
		return nil, errZuGross
	}

	// Unmarshal
	rdata := &data.ResponseData{}
	err = json.Unmarshal(jsonData, rdata)
	rdata.Bereinigen()

	rdata.CustomFields = make(map[string]interface{})
	if len(customFields) == 0 {
		// Neanderfunk: gjson.Valid arbeitet rekursiv ohne Tiefengrenze; tief
		// geschachtelte Klammern beendeten den Prozess mit einem
		// Stack-Ueberlauf. Ohne custom_fields wird es nicht gebraucht.
	} else if !json.Valid(jsonData) {
		log.WithField("bytes", len(jsonData)).Info("JSON data is invalid")
	} else {
		jsonParsed := gjson.Parse(string(jsonData))
		for _, customField := range customFields {
			field := jsonParsed.Get(customField.Path)
			if field.Exists() {
				rdata.CustomFields[customField.Name] = field.String()
			}
		}
	}

	return rdata, err
}
