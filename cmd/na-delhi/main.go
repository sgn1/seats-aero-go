package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	seatsaero "github.com/sgn1/seats-aero-go"
)

var northAmericaDefault = []string{
	"JFK", "EWR", "BOS", "IAD", "ATL", "MIA", "ORD", "DFW", "IAH", "DEN",
	"LAX", "SFO", "SEA", "YVR", "YYZ", "YUL",
}

func main() {
	var (
		source  = flag.String("source", "aeroplan", "Seats.aero source program (e.g. aeroplan, united)")
		origins = flag.String("origins", strings.Join(northAmericaDefault, ","), "comma-separated origin airports")
		dest    = flag.String("dest", "DEL", "destination airport")
		start   = flag.String("start", time.Now().Format("2006-01-02"), "start date YYYY-MM-DD")
		end     = flag.String("end", time.Now().AddDate(0, 1, 0).Format("2006-01-02"), "end date YYYY-MM-DD")
		cabins  = flag.String("cabins", "business,first", "comma-separated cabins")
		take    = flag.Int("take", 500, "max results per call (10..1000)")
	)
	flag.Parse()

	apiKey := strings.TrimSpace(os.Getenv("SEATS_AERO_API_KEY"))
	if apiKey == "" {
		log.Fatal("missing SEATS_AERO_API_KEY")
	}

	budget := seatsaero.DailyBudget{Limit: 1000}
	if err := budget.Consume(1); err != nil {
		log.Fatal(err)
	}

	client := seatsaero.NewClient(seatsaero.Config{APIKey: apiKey})
	ctx := context.Background()

	includeTrips := false
	params := seatsaero.CachedSearchParams{
		OriginAirport:      *origins,
		DestinationAirport: strings.ToUpper(*dest),
		StartDate:          *start,
		EndDate:            *end,
		Sources:            *source,
		Cabins:             *cabins,
		Take:               take,
		IncludeTrips:       &includeTrips,
	}

	resp, err := client.CachedSearch(ctx, params)
	if err != nil {
		log.Fatalf("search failed: %v", err)
	}

	if len(resp.Data) == 0 {
		fmt.Println("No matching award availability found.")
		return
	}

	sort.Slice(resp.Data, func(i, j int) bool {
		if resp.Data[i].Date == resp.Data[j].Date {
			return mileageScore(resp.Data[i]) < mileageScore(resp.Data[j])
		}
		return resp.Data[i].Date < resp.Data[j].Date
	})

	fmt.Printf("Found %d options (%s -> %s)\n\n", len(resp.Data), *origins, strings.ToUpper(*dest))
	for i, a := range resp.Data {
		if i >= 50 {
			fmt.Println("...truncated to first 50 results")
			break
		}
		fmt.Printf("%s  %s-%s  Y:%s W:%s J:%s F:%s  miles[Y/W/J/F]=%s/%s/%s/%s\n",
			a.Date,
			a.OriginAirport,
			a.DestinationAirport,
			yn(a.YAvailable), yn(a.WAvailable), yn(a.JAvailable), yn(a.FAvailable),
			miles(a.YMileageCost), miles(a.WMileageCost), miles(a.JMileageCost), miles(a.FMileageCost),
		)
	}
}

func yn(v bool) string {
	if v {
		return "✅"
	}
	return "-"
}

func miles(v *int) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *v)
}

func mileageScore(a seatsaero.Availability) int {
	best := 1<<31 - 1
	for _, ptr := range []*int{a.YMileageCost, a.WMileageCost, a.JMileageCost, a.FMileageCost} {
		if ptr != nil && *ptr < best {
			best = *ptr
		}
	}
	if best == 1<<31-1 {
		return 1<<31 - 1
	}
	return best
}
