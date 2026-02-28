package seatsaero

import "net/url"

type RoutesParams struct {
	Source string
}

type CachedSearchParams struct {
	OriginAirport      string
	DestinationAirport string
	StartDate          string
	EndDate            string
	Cursor             *int
	Take               *int
	OrderBy            string
	Skip               *int
	IncludeTrips       *bool
	OnlyDirectFlights  *bool
	Carriers           string
	IncludeFiltered    *bool
	Sources            string
	MinifyTrips        *bool
	Cabins             string
}

func (p CachedSearchParams) ToQuery() url.Values {
	q := url.Values{}
	q.Set("origin_airport", p.OriginAirport)
	q.Set("destination_airport", p.DestinationAirport)
	if p.StartDate != "" {
		q.Set("start_date", p.StartDate)
	}
	if p.EndDate != "" {
		q.Set("end_date", p.EndDate)
	}
	if p.Cursor != nil {
		q.Set("cursor", itoa(*p.Cursor))
	}
	if p.Take != nil {
		q.Set("take", itoa(*p.Take))
	}
	if p.OrderBy != "" {
		q.Set("order_by", p.OrderBy)
	}
	if p.Skip != nil {
		q.Set("skip", itoa(*p.Skip))
	}
	if p.IncludeTrips != nil {
		q.Set("include_trips", btoa(*p.IncludeTrips))
	}
	if p.OnlyDirectFlights != nil {
		q.Set("only_direct_flights", btoa(*p.OnlyDirectFlights))
	}
	if p.Carriers != "" {
		q.Set("carriers", p.Carriers)
	}
	if p.IncludeFiltered != nil {
		q.Set("include_filtered", btoa(*p.IncludeFiltered))
	}
	if p.Sources != "" {
		q.Set("sources", p.Sources)
	}
	if p.MinifyTrips != nil {
		q.Set("minify_trips", btoa(*p.MinifyTrips))
	}
	if p.Cabins != "" {
		q.Set("cabins", p.Cabins)
	}
	return q
}

type BulkAvailabilityParams struct {
	Source string
	Cursor *int
	Take   *int
}

func (p BulkAvailabilityParams) ToQuery() url.Values {
	q := url.Values{}
	q.Set("source", p.Source)
	if p.Cursor != nil {
		q.Set("cursor", itoa(*p.Cursor))
	}
	if p.Take != nil {
		q.Set("take", itoa(*p.Take))
	}
	return q
}

type RoutesResponse struct {
	Data []Route `json:"data"`
}

type Route struct {
	ID                 string `json:"ID"`
	Source             string `json:"Source"`
	OriginAirport      string `json:"OriginAirport"`
	DestinationAirport string `json:"DestinationAirport"`
	NumDaysOut         int    `json:"NumDaysOut"`
}

type CachedSearchResponse struct {
	Data   []Availability `json:"data"`
	Cursor *int           `json:"cursor,omitempty"`
}

type BulkAvailabilityResponse struct {
	Data   []Availability `json:"data"`
	Cursor *int           `json:"cursor,omitempty"`
}

type Availability struct {
	ID                 string     `json:"ID"`
	RouteID            string     `json:"RouteID"`
	Source             string     `json:"Source"`
	OriginAirport      string     `json:"OriginAirport"`
	DestinationAirport string     `json:"DestinationAirport"`
	Date               string     `json:"Date"`
	YAvailable         bool       `json:"YAvailable"`
	WAvailable         bool       `json:"WAvailable"`
	JAvailable         bool       `json:"JAvailable"`
	FAvailable         bool       `json:"FAvailable"`
	YMileageCost       *int       `json:"YMileageCost,omitempty"`
	WMileageCost       *int       `json:"WMileageCost,omitempty"`
	JMileageCost       *int       `json:"JMileageCost,omitempty"`
	FMileageCost       *int       `json:"FMileageCost,omitempty"`
	UpdatedAt          string     `json:"UpdatedAt,omitempty"`
	Trips              []TripLite `json:"Trips,omitempty"`
}

type TripLite struct {
	ID                 string `json:"ID"`
	OriginAirport      string `json:"OriginAirport"`
	DestinationAirport string `json:"DestinationAirport"`
	FlightNumber       string `json:"FlightNumber,omitempty"`
	Aircraft           string `json:"Aircraft,omitempty"`
}
