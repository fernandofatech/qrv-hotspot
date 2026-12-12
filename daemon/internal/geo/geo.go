// Package geo places a caller on the map from the RadioID city, state and country: the centre of the
// state when it is known (Brazil, United States, Canada, Australia), otherwise the centre of the country.
// Never the exact address.
package geo

import "strings"

type place struct {
	ISO      string
	Lat, Lon float64
}

// states: approximate centres of the states/provinces, keyed "country/state" in lower case.
var states = map[string][2]float64{
	// Brazil
	"brazil/acre": {-9.0, -70.5}, "brazil/alagoas": {-9.6, -36.6}, "brazil/amapa": {1.4, -51.8}, "brazil/amazonas": {-4.2, -64.6},
	"brazil/bahia": {-12.5, -41.7}, "brazil/ceara": {-5.2, -39.5}, "brazil/distrito federal": {-15.8, -47.9},
	"brazil/espirito santo": {-19.6, -40.6}, "brazil/goias": {-15.9, -49.6}, "brazil/maranhao": {-5.1, -45.3},
	"brazil/mato grosso": {-12.9, -55.9}, "brazil/mato grosso do sul": {-20.5, -54.6}, "brazil/minas gerais": {-18.5, -44.6},
	"brazil/para": {-4.0, -52.5}, "brazil/paraiba": {-7.1, -36.7}, "brazil/parana": {-24.6, -51.6}, "brazil/pernambuco": {-8.4, -37.9},
	"brazil/piaui": {-7.5, -42.8}, "brazil/rio de janeiro": {-22.3, -42.7}, "brazil/rio grande do norte": {-5.8, -36.6},
	"brazil/rio grande do sul": {-30.0, -53.3}, "brazil/rondonia": {-10.9, -62.8}, "brazil/roraima": {2.1, -61.4},
	"brazil/santa catarina": {-27.2, -50.4}, "brazil/sao paulo": {-22.3, -48.6}, "brazil/sergipe": {-10.6, -37.4},
	"brazil/tocantins": {-10.2, -48.3},
	// United States
	"united states/alabama": {32.8, -86.8}, "united states/alaska": {64.0, -152.0}, "united states/arizona": {34.3, -111.7},
	"united states/arkansas": {34.9, -92.4}, "united states/california": {37.2, -119.4}, "united states/colorado": {39.0, -105.5},
	"united states/connecticut": {41.6, -72.7}, "united states/delaware": {39.0, -75.5}, "united states/florida": {28.6, -82.4},
	"united states/georgia": {32.7, -83.4}, "united states/hawaii": {20.8, -156.3}, "united states/idaho": {44.4, -114.6},
	"united states/illinois": {40.0, -89.2}, "united states/indiana": {39.9, -86.3}, "united states/iowa": {42.1, -93.5},
	"united states/kansas": {38.5, -98.4}, "united states/kentucky": {37.5, -85.3}, "united states/louisiana": {31.1, -92.0},
	"united states/maine": {45.4, -69.2}, "united states/maryland": {39.0, -76.8}, "united states/massachusetts": {42.3, -71.8},
	"united states/michigan": {44.3, -85.4}, "united states/minnesota": {46.3, -94.3}, "united states/mississippi": {32.7, -89.7},
	"united states/missouri": {38.4, -92.5}, "united states/montana": {47.0, -109.6}, "united states/nebraska": {41.5, -99.8},
	"united states/nevada": {39.3, -116.6}, "united states/new hampshire": {43.7, -71.6}, "united states/new jersey": {40.2, -74.7},
	"united states/new mexico": {34.4, -106.1}, "united states/new york": {42.9, -75.5}, "united states/north carolina": {35.6, -79.4},
	"united states/north dakota": {47.5, -100.5}, "united states/ohio": {40.3, -82.8}, "united states/oklahoma": {35.6, -97.5},
	"united states/oregon": {43.9, -120.6}, "united states/pennsylvania": {40.9, -77.8}, "united states/rhode island": {41.7, -71.5},
	"united states/south carolina": {33.9, -80.9}, "united states/south dakota": {44.4, -100.2}, "united states/tennessee": {35.9, -86.4},
	"united states/texas": {31.5, -99.3}, "united states/utah": {39.3, -111.7}, "united states/vermont": {44.1, -72.7},
	"united states/virginia": {37.5, -78.9}, "united states/washington": {47.4, -120.5}, "united states/west virginia": {38.6, -80.6},
	"united states/wisconsin": {44.6, -89.9}, "united states/wyoming": {43.0, -107.6},
	// Canada
	"canada/alberta": {54.5, -114.8}, "canada/british columbia": {53.7, -125.0}, "canada/manitoba": {54.9, -97.4},
	"canada/new brunswick": {46.6, -66.4}, "canada/newfoundland and labrador": {50.0, -60.0}, "canada/nova scotia": {45.0, -63.0},
	"canada/ontario": {47.0, -84.0}, "canada/prince edward island": {46.3, -63.3}, "canada/quebec": {50.5, -72.0},
	"canada/saskatchewan": {54.0, -106.0},
	// Australia
	"australia/new south wales": {-32.2, 147.0}, "australia/queensland": {-22.5, 144.5}, "australia/south australia": {-30.0, 135.8},
	"australia/tasmania": {-42.0, 146.6}, "australia/victoria": {-36.9, 144.3}, "australia/western australia": {-25.5, 122.0},
}

var fold = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")

func norm(s string) string {
	return strings.Join(strings.Fields(fold.Replace(strings.ToLower(s))), " ")
}

// Locate returns ISO code and approximate position (ok false when the country is unknown).
func Locate(state, country string) (iso string, lat, lon float64, ok bool) {
	c := norm(country)
	if c == "usa" || c == "united states of america" {
		c = "united states"
	}
	p, found := countries[c]
	if !found {
		return "", 0, 0, false
	}
	if s, ok := states[c+"/"+norm(state)]; ok {
		return p.ISO, s[0], s[1], true
	}
	return p.ISO, p.Lat, p.Lon, true
}
