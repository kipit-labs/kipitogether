package hikes

import (
	"encoding/xml"
	"strconv"

	"github.com/kipit-labs/kipitogether/internal/domain"
)

type (
	gpxFile struct {
		XMLName  xml.Name     `xml:"http://www.topografix.com/GPX/1/1 gpx"`
		Version  string       `xml:"version,attr"`
		Creator  string       `xml:"creator,attr"`
		Name     string       `xml:"trk>name"`
		Segments []gpxSegment `xml:"trk>trkseg"`
	}
	gpxSegment struct {
		Points []gpxPoint `xml:"trkpt"`
	}
	gpxPoint struct {
		Lat string `xml:"lat,attr"`
		Lon string `xml:"lon,attr"`
		Ele string `xml:"ele,omitempty"`
	}
)

// gpx is a hike's track as a file, without times: nobody walked it yet.
func gpx(h domain.Hike) ([]byte, error) {
	f := gpxFile{Version: "1.1", Creator: "kipitogether", Name: h.Name}
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	for _, seg := range h.Track {
		var s gpxSegment
		for _, p := range seg {
			pt := gpxPoint{Lon: num(p[0]), Lat: num(p[1])}
			if len(p) > 2 {
				pt.Ele = num(p[2])
			}
			s.Points = append(s.Points, pt)
		}
		f.Segments = append(f.Segments, s)
	}
	raw, err := xml.Marshal(f)
	return append([]byte(xml.Header), raw...), err
}
