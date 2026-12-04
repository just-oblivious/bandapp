// Command seed fills an empty database with sample data: fictional metal bands,
// venues and festivals, spread over past and upcoming events. Some bands and
// venues get a generated logo (SVG wordmarks and emblems for bands, PNG badges
// for venues); the rest are left without one.
//
// All names are made up for testing.
//
//	go run ./cmd/seed [-db app.db]
package main

import (
	"bandapp/internal/models"
	"bandapp/internal/store"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"html"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"strings"
	"time"
)

// logoKind selects the logo generated for a band or venue.
type logoKind int

const (
	noLogo logoKind = iota

	// Band logos (SVG).
	chromeLogo // metallic wordmark between two rules
	bloodLogo  // red slanted wordmark with drips
	frostLogo  // icy spaced wordmark under icicle spikes
	emblemLogo // round seal with initials and the name along the edge

	// Venue logos (PNG).
	hallBadge   // gabled concert hall
	clubBadge   // flat-roofed club with a neon sign
	castleBadge // battlements
	tentBadge   // festival tent
)

type band struct {
	name string
	note string
	logo logoKind
}

type venue struct {
	name string
	city string
	note string
	logo logoKind
}

type event struct {
	date  string
	name  string
	venue string
	bands []string // in running order, headliner last
	note  string
}

var bands = []band{
	{"Gravewarden", "Doom with a church organ. Played a 40 minute song as an encore.", chromeLogo},
	{"Sablethrone", "", bloodLogo},
	{"The Rust Choir", "Sludge from the harbour. Singer works at the docks.", noLogo},
	{"Hollow Meridian", "Progressive, lots of 7/8. Great merch.", frostLogo},
	{"Frostbitten Oath", "Atmospheric black metal, corpse paint included.", frostLogo},
	{"Cinderwolf", "Classic heavy metal, twin guitars, leather jackets.", emblemLogo},
	{"Obsidian Tide", "", noLogo},
	{"Velvet Guillotine", "Gothic metal. Bought the vinyl.", bloodLogo},
	{"Moloch's Orchard", "Folk metal with a hurdy-gurdy player.", emblemLogo},
	{"Thornspire", "", chromeLogo},
	{"Abyssal Lighthouse", "Post-metal, hardly any vocals. Bring earplugs.", noLogo},
	{"Northern Hearse", "", frostLogo},
	{"Black Tulip Ritual", "Dutch occult rock, the singer hands out tulips.", emblemLogo},
	{"Saltmarsh Prophets", "", noLogo},
	{"Ironvine", "Thrash. Biggest circle pit of the year.", chromeLogo},
	{"Doomkettle", "Stoner doom, songs about tea.", noLogo},
	{"Starless Forge", "Symphonic power metal, keytar solo.", chromeLogo},
	{"Wolves of Weert", "Local heroes.", noLogo},
	{"Necrogarden", "Old-school death metal.", bloodLogo},
	{"Pale Monolith", "", noLogo},
	{"Krakenwake", "Pirate metal, inflatable kraken crowd surfed.", emblemLogo},
	{"Bleak Harbour", "", noLogo},
	{"Silent Anvil", "Instrumental, very loud.", noLogo},
	{"Gorehound", "", bloodLogo},
	{"Ashen Cathedral", "Funeral doom. Five songs in an hour.", noLogo},
	{"Vortex Pilgrim", "", noLogo},
}

var venues = []venue{
	{"De Gieterij", "Eindhoven", "Lockers are €3.50, bring coins. Best sound is left of the mixing desk.", hallBadge},
	{"Café De Nachtuil", "Eindhoven", "Free entry, beer is cheap, stage is a corner of the room.", noLogo},
	{"The Rusty Anchor", "Rotterdam", "Tiny stage, low ceiling.", clubBadge},
	{"Kelderkerk", "Tilburg", "Former church, amazing acoustics for doom.", noLogo},
	{"Het Zwarte Paard", "Utrecht", "", clubBadge},
	{"Hall of Hammers", "Antwerp", "Park at the P+R and take the tram.", castleBadge},
	{"Die Schmiede", "Cologne", "Train takes 2.5 hours; last train back leaves at 23:40.", noLogo},
	{"Steamworks", "Nijmegen", "", noLogo},
	{"De Bunker", "Groningen", "", hallBadge},
	{"Heideveld Festival Grounds", "Lommel", "Camping opens the day before. Bring boots, it's always muddy.", tentBadge},
	{"Kasteelweide", "Gemert", "Open air in a castle garden. Shuttle bus from Helmond station.", castleBadge},
}

// events lists past events with fixed dates. upcomingEvents are relative to
// today so the "upcoming" part of the event list is never empty.
var events = []event{
	{"2023-03-17", "", "De Gieterij", []string{"Wolves of Weert", "Ironvine"}, "First show of the year."},
	{"2023-05-06", "Kelder Metal Days", "Kelderkerk", []string{"Pale Monolith", "Doomkettle", "Ashen Cathedral", "Gravewarden"}, "Four doom bands in a church. Heavy."},
	{"2023-06-23", "Ironfields Open Air - Friday", "Heideveld Festival Grounds",
		[]string{"Bleak Harbour", "Krakenwake", "Necrogarden", "Hollow Meridian", "Frostbitten Oath", "Starless Forge"},
		"Rain all day, Starless Forge saved it."},
	{"2023-06-24", "Ironfields Open Air - Saturday", "Heideveld Festival Grounds",
		[]string{"Silent Anvil", "Saltmarsh Prophets", "Gorehound", "Moloch's Orchard", "Velvet Guillotine", "Thornspire", "Cinderwolf"},
		"Sun! Lost my voice during Cinderwolf."},
	{"2023-10-14", "", "The Rusty Anchor", []string{"The Rust Choir", "Obsidian Tide"}, ""},
	{"2023-12-09", "Winterdoom Fest", "Hall of Hammers",
		[]string{"Abyssal Lighthouse", "Northern Hearse", "Frostbitten Oath", "Gravewarden", "Ashen Cathedral"}, ""},
	{"2024-02-02", "", "Café De Nachtuil", []string{"Vortex Pilgrim", "Wolves of Weert"}, "Free show, packed."},
	{"2024-04-19", "Black Tulip Ritual - Bloom Tour", "Het Zwarte Paard", []string{"Velvet Guillotine", "Black Tulip Ritual"}, "Got a tulip."},
	{"2024-06-29", "Bonfire of Riffs", "Kasteelweide",
		[]string{"Doomkettle", "Saltmarsh Prophets", "Krakenwake", "Ironvine", "Starless Forge", "Sablethrone"},
		"Hottest day of the year, the castle moat looked tempting."},
	{"2024-09-21", "", "Die Schmiede", []string{"Gorehound", "Necrogarden"}, "Worth the train ride."},
	{"2024-11-30", "", "Steamworks", []string{"Silent Anvil", "Abyssal Lighthouse"}, ""},
	{"2025-03-08", "", "De Gieterij", []string{"Thornspire", "Cinderwolf"}, ""},
	{"2025-05-10", "Kelder Metal Days", "Kelderkerk", []string{"Bleak Harbour", "The Rust Choir", "Pale Monolith", "Ashen Cathedral"}, ""},
	{"2025-06-27", "Ironfields Open Air - Friday", "Heideveld Festival Grounds",
		[]string{"Vortex Pilgrim", "Obsidian Tide", "Northern Hearse", "Hollow Meridian", "Gravewarden", "Black Tulip Ritual"}, ""},
	{"2025-06-28", "Ironfields Open Air - Saturday", "Heideveld Festival Grounds",
		[]string{"Wolves of Weert", "Moloch's Orchard", "Necrogarden", "Ironvine", "Sablethrone", "Starless Forge", "Cinderwolf"},
		"Best festival day ever."},
	{"2025-10-04", "", "De Bunker", []string{"Frostbitten Oath", "Northern Hearse"}, "Long drive, cold venue, fitting."},
	{"2025-12-13", "Winterdoom Fest", "Hall of Hammers", []string{"Doomkettle", "Pale Monolith", "Abyssal Lighthouse", "Gravewarden"}, ""},
	{"2026-03-21", "", "The Rusty Anchor", []string{"Krakenwake"}, "Crowd surfing in a room for 150 people."},
	{"2026-06-27", "Bonfire of Riffs", "Kasteelweide",
		[]string{"Silent Anvil", "Gorehound", "Velvet Guillotine", "Hollow Meridian", "Thornspire", "Starless Forge"}, ""},
	{"2026-09-12", "", "Het Zwarte Paard", []string{"Saltmarsh Prophets", "Sablethrone"}, ""},
}

var upcomingEvents = []struct {
	inDays int
	event
}{
	{12, event{"", "", "De Gieterij", []string{"Wolves of Weert", "Cinderwolf"}, "Tickets in the mail."}},
	{40, event{"", "Winterdoom Fest", "Hall of Hammers", []string{"Northern Hearse", "Ashen Cathedral", "Frostbitten Oath", "Gravewarden"}, ""}},
	{95, event{"", "", "Die Schmiede", []string{"Necrogarden", "Ironvine"}, "Book the train."}},
	{210, event{"", "Ironfields Open Air - Saturday", "Heideveld Festival Grounds",
		[]string{"Vortex Pilgrim", "Krakenwake", "Moloch's Orchard", "Sablethrone", "Black Tulip Ritual", "Starless Forge"}, ""}},
}

func main() {
	dbPath := flag.String("db", envOr("BANDAPP_DB", "app.db"), "path to the sqlite database (env BANDAPP_DB)")
	flag.Parse()

	if err := run(context.Background(), *dbPath); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func run(ctx context.Context, dbPath string) (err error) {
	s, err := store.NewStore(dbPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.Close()) }()

	existing, err := s.ListBands(ctx, "")
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return fmt.Errorf("%s already contains data; seed an empty database", dbPath)
	}

	bandIDs := make(map[string]int64, len(bands))
	for _, b := range bands {
		rec := models.BandCreate{Name: b.name, Note: optional(b.note)}
		if b.logo != noLogo {
			logo := bandLogo(b.name, b.logo)
			rec.Logo = &logo
		}
		id, err := s.CreateBand(ctx, &rec)
		if err != nil {
			return fmt.Errorf("band %s: %w", b.name, err)
		}
		bandIDs[b.name] = id
	}

	venueIDs := make(map[string]int64, len(venues))
	for _, v := range venues {
		rec := models.VenueCreate{Name: v.name, City: v.city, Note: optional(v.note)}
		if v.logo != noLogo {
			logo, err := venueLogo(v.name, v.logo)
			if err != nil {
				return fmt.Errorf("venue %s logo: %w", v.name, err)
			}
			rec.Logo = &logo
		}
		id, err := s.CreateVenue(ctx, &rec)
		if err != nil {
			return fmt.Errorf("venue %s: %w", v.name, err)
		}
		venueIDs[v.name] = id
	}

	all := append([]event(nil), events...)
	today := time.Now()
	for _, u := range upcomingEvents {
		u.date = today.AddDate(0, 0, u.inDays).Format(time.DateOnly)
		all = append(all, u.event)
	}

	for _, e := range all {
		venueID, ok := venueIDs[e.venue]
		if !ok {
			return fmt.Errorf("event %s: unknown venue %q", e.date, e.venue)
		}
		lineup := make([]models.EventBand, len(e.bands))
		for i, name := range e.bands {
			if lineup[i].BandID, ok = bandIDs[name]; !ok {
				return fmt.Errorf("event %s: unknown band %q", e.date, name)
			}
		}
		if n := len(lineup); n > 0 {
			lineup[n-1].Headliner = true // bands are in running order, headliner last
		}
		rec := models.EventCreate{
			Date:    e.date,
			Time:    "20:00",
			Name:    optional(e.name),
			Note:    optional(e.note),
			VenueID: &venueID,
			Bands:   &lineup,
		}
		if _, err := s.CreateEvent(ctx, &rec); err != nil {
			return fmt.Errorf("event %s: %w", e.date, err)
		}
	}

	log.Printf("seeded %s: %d bands, %d venues, %d events", dbPath, len(bands), len(venues), len(all))
	return nil
}

// optional returns nil for an empty string, so the column is stored as NULL.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nameHash gives each name a stable number to derive colours and details from.
func nameHash(name string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(name))
	return h.Sum32()
}

// ---------- band logos (SVG) ----------

func bandLogo(name string, kind logoKind) []byte {
	var svg string
	switch kind {
	case chromeLogo:
		svg = chromeSVG(name)
	case bloodLogo:
		svg = bloodSVG(name)
	case frostLogo:
		svg = frostSVG(name)
	case emblemLogo:
		svg = emblemSVG(name)
	default:
		panic(fmt.Sprintf("no band logo for kind %d", kind))
	}
	return []byte(svg)
}

// fontSize shrinks long names so they fit the width of a wordmark.
func fontSize(text string, width, maxSize, charWidth float64) float64 {
	return math.Min(maxSize, width/(float64(len([]rune(text)))*charWidth))
}

func chromeSVG(name string) string {
	text := strings.ToUpper(name)
	size := fontSize(text, 440, 72, 0.62)
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="480" height="160" viewBox="0 0 480 160">
<defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#ffffff"/><stop offset="0.45" stop-color="#9aa3ad"/>
<stop offset="0.55" stop-color="#4b525a"/><stop offset="1" stop-color="#d7dde3"/>
</linearGradient></defs>
<rect x="30" y="28" width="420" height="4" fill="url(#g)"/>
<rect x="30" y="128" width="420" height="4" fill="url(#g)"/>
<text x="240" y="80" text-anchor="middle" dominant-baseline="central"
 font-family="Impact, 'Arial Narrow', sans-serif" font-weight="900" font-size="%.0f" letter-spacing="2"
 fill="url(#g)" stroke="#1a1d21" stroke-width="2">%s</text>
</svg>`, size, html.EscapeString(text))
}

func bloodSVG(name string) string {
	h := nameHash(name)
	size := fontSize(name, 420, 76, 0.55)
	var drips strings.Builder
	for i := range 7 {
		x := 60 + float64((h>>(i*3))%360)
		l := 14 + float64((h>>(i*2))%30)
		fmt.Fprintf(&drips, `<path d="M%.0f 96 q3 %.0f 0 %.0f q-3 -6 0 -%.0f z" fill="#a00d0d"/>`, x, l/2, l, l)
		fmt.Fprintf(&drips, `<circle cx="%.0f" cy="%.0f" r="3.5" fill="#a00d0d"/>`, x, 96+l)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="480" height="160" viewBox="0 0 480 160">
%s
<text x="240" y="72" text-anchor="middle" dominant-baseline="central" transform="skewX(-12) translate(16 0)"
 font-family="Georgia, 'Times New Roman', serif" font-style="italic" font-weight="bold" font-size="%.0f"
 fill="#d21414" stroke="#3a0000" stroke-width="1.5">%s</text>
</svg>`, drips.String(), size, html.EscapeString(name))
}

func frostSVG(name string) string {
	text := strings.ToUpper(name)
	size := fontSize(text, 420, 52, 0.85)
	var spikes strings.Builder
	for i := range 13 {
		x := 40 + float64(i)*33.3
		top := 18 + float64((nameHash(name)>>i)%22)
		fmt.Fprintf(&spikes, `<path d="M%.1f 62 L%.1f %.0f L%.1f 62 z" fill="#bfe6ff" opacity="0.85"/>`, x-8, x, top, x+8)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="480" height="160" viewBox="0 0 480 160">
%s
<rect x="30" y="60" width="420" height="3" fill="#bfe6ff"/>
<text x="240" y="104" text-anchor="middle" dominant-baseline="central"
 font-family="'Times New Roman', serif" font-size="%.0f" letter-spacing="6"
 fill="#e8f6ff" stroke="#3b7fb0" stroke-width="1">%s</text>
</svg>`, spikes.String(), size, html.EscapeString(text))
}

func emblemSVG(name string) string {
	hue := nameHash(name) % 360
	var initials []rune
	for w := range strings.FieldsSeq(name) {
		if r := []rune(w)[0]; r >= 'A' && r <= 'Z' && len(initials) < 2 {
			initials = append(initials, r)
		}
	}
	ring := fmt.Sprintf("hsl(%d 70%% 55%%)", hue)
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">
<defs><path id="arc" d="M120 120 m-88 0 a88 88 0 1 1 176 0 a88 88 0 1 1 -176 0"/></defs>
<circle cx="120" cy="120" r="112" fill="hsl(%d 45%% 12%%)" stroke="%s" stroke-width="6"/>
<circle cx="120" cy="120" r="70" fill="none" stroke="%s" stroke-width="2"/>
<text font-family="Georgia, serif" font-weight="bold" font-size="20" letter-spacing="3" fill="%s">
<textPath href="#arc" startOffset="25%%" text-anchor="middle">%s</textPath></text>
<text x="120" y="122" text-anchor="middle" dominant-baseline="central"
 font-family="Georgia, serif" font-weight="bold" font-size="64" fill="#f4ede0">%s</text>
</svg>`, hue, ring, ring, ring, html.EscapeString(strings.ToUpper(name)), string(initials))
}

// ---------- venue logos (PNG) ----------

const (
	badgeSize = 256
	samples   = 4 // per axis, for anti-aliasing
)

// shapeFunc reports the colour at a point in the unit square, and whether the
// point is covered at all.
type shapeFunc func(x, y float64) (color.NRGBA, bool)

func venueLogo(name string, kind logoKind) ([]byte, error) {
	h := nameHash(name)
	bg := hsl(float64(h%360), 0.55, 0.22)
	accent := hsl(float64((h/360)%360), 0.85, 0.6)
	light := color.NRGBA{0xf4, 0xed, 0xe0, 0xff}

	var building func(x, y float64) bool
	var details func(x, y float64) bool
	switch kind {
	case hallBadge:
		building = func(x, y float64) bool {
			return inRect(x, y, 0.28, 0.45, 0.72, 0.76) || inTriangle(x, y, 0.22, 0.47, 0.5, 0.24, 0.78, 0.47)
		}
		details = func(x, y float64) bool {
			return inRect(x, y, 0.45, 0.6, 0.55, 0.76) || inCircle(x, y, 0.5, 0.38, 0.045)
		}
	case clubBadge:
		building = func(x, y float64) bool { return inRect(x, y, 0.24, 0.42, 0.76, 0.76) }
		details = func(x, y float64) bool {
			return inRect(x, y, 0.3, 0.48, 0.7, 0.55) || inRect(x, y, 0.44, 0.62, 0.56, 0.76)
		}
	case castleBadge:
		building = func(x, y float64) bool {
			if inRect(x, y, 0.26, 0.42, 0.74, 0.76) {
				return true
			}
			// Battlements: five merlons along the top.
			if y >= 0.33 && y < 0.42 && x >= 0.26 && x < 0.74 {
				return int((x-0.26)/(0.48/9))%2 == 0
			}
			return false
		}
		details = func(x, y float64) bool {
			return inCircle(x, y, 0.5, 0.64, 0.07) && y < 0.76 || inRect(x, y, 0.43, 0.64, 0.57, 0.76)
		}
	case tentBadge:
		building = func(x, y float64) bool { return inTriangle(x, y, 0.2, 0.76, 0.5, 0.26, 0.8, 0.76) }
		details = func(x, y float64) bool {
			return inTriangle(x, y, 0.42, 0.76, 0.5, 0.56, 0.58, 0.76) || inRect(x, y, 0.495, 0.18, 0.505, 0.27) ||
				inTriangle(x, y, 0.505, 0.18, 0.58, 0.205, 0.505, 0.23)
		}
	default:
		return nil, fmt.Errorf("no venue logo for kind %d", kind)
	}

	shape := func(x, y float64) (color.NRGBA, bool) {
		switch {
		case !inCircle(x, y, 0.5, 0.5, 0.48):
			return color.NRGBA{}, false
		case !inCircle(x, y, 0.5, 0.5, 0.43):
			return accent, true
		case details(x, y):
			return accent, true
		case building(x, y):
			return light, true
		case inRect(x, y, 0.14, 0.76, 0.86, 0.79):
			return light, true // ground line
		default:
			return bg, true
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, render(shape)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// render rasterises shape with supersampling for smooth edges.
func render(shape shapeFunc) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, badgeSize, badgeSize))
	for py := range badgeSize {
		for px := range badgeSize {
			var r, g, b, a float64
			for sy := range samples {
				for sx := range samples {
					x := (float64(px) + (float64(sx)+0.5)/samples) / badgeSize
					y := (float64(py) + (float64(sy)+0.5)/samples) / badgeSize
					if c, ok := shape(x, y); ok {
						r += float64(c.R)
						g += float64(c.G)
						b += float64(c.B)
						a++
					}
				}
			}
			if a == 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(r / a), G: uint8(g / a), B: uint8(b / a),
				A: uint8(255 * a / (samples * samples)),
			})
		}
	}
	return img
}

func inCircle(x, y, cx, cy, r float64) bool {
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

func inRect(x, y, x0, y0, x1, y1 float64) bool {
	return x >= x0 && x < x1 && y >= y0 && y < y1
}

func inTriangle(x, y, x0, y0, x1, y1, x2, y2 float64) bool {
	side := func(ax, ay, bx, by float64) float64 { return (x-bx)*(ay-by) - (ax-bx)*(y-by) }
	d0, d1, d2 := side(x0, y0, x1, y1), side(x1, y1, x2, y2), side(x2, y2, x0, y0)
	neg := d0 < 0 || d1 < 0 || d2 < 0
	pos := d0 > 0 || d1 > 0 || d2 > 0
	return !neg || !pos
}

// hsl converts hue (degrees), saturation and lightness (0-1) to a colour.
func hsl(h, s, l float64) color.NRGBA {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	return color.NRGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 0xff}
}
