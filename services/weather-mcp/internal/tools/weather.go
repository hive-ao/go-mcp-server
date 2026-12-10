// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const placeHelp = "place name, tried through geocoding (first match). Use an English name or the full administrative name — \"Seoul\" and \"서울특별시\" work, the short \"서울\" returns nothing. Do not call geocode first just for this"
const attribution = " Open-Meteo data is CC BY 4.0; the result carries an attribution field — keep it when quoting."

// Location is how a weather call picks its place. All three empty means the
// person's configured default location.
type Location struct {
	Place string   `json:"place,omitempty" jsonschema:"place name, tried through geocoding (first match). Use an English name or the full administrative name: Seoul or 서울특별시 work, the short 서울 returns nothing. Omit to use latitude/longitude or the configured default location"`
	Lat   *float64 `json:"latitude,omitempty" jsonschema:"latitude -90..90; give together with longitude"`
	Lon   *float64 `json:"longitude,omitempty" jsonschema:"longitude -180..180; give together with latitude"`
}

func (l Location) apply(f *flags) error {
	if (l.Lat == nil) != (l.Lon == nil) {
		return errors.New("latitude와 longitude는 함께 주어야 합니다")
	}
	if strings.TrimSpace(l.Place) != "" && l.Lat != nil {
		return errors.New("place와 latitude/longitude 중 하나만 주세요")
	}
	f.str("place", l.Place)
	f.float("lat", l.Lat)
	f.float("lon", l.Lon)
	return nil
}

// Units are the unit overrides shared by forecast and history.
type Units struct {
	TemperatureUnit   string `json:"temperature_unit,omitempty" jsonschema:"celsius or fahrenheit (default: the configured unit)"`
	WindSpeedUnit     string `json:"wind_speed_unit,omitempty" jsonschema:"kmh, ms, mph or kn"`
	PrecipitationUnit string `json:"precipitation_unit,omitempty" jsonschema:"mm or inch"`
}

func (u Units) apply(f *flags) {
	f.str("temperature-unit", u.TemperatureUnit)
	f.str("wind-speed-unit", u.WindSpeedUnit)
	f.str("precipitation-unit", u.PrecipitationUnit)
}

// ForecastInput is the input for the forecast tool.
type ForecastInput struct {
	Location
	Units
	Current  string `json:"current,omitempty" jsonschema:"comma-separated current variables (for example temperature_2m,weather_code)"`
	Hourly   string `json:"hourly,omitempty" jsonschema:"comma-separated hourly variables (for example temperature_2m,precipitation_probability)"`
	Daily    string `json:"daily,omitempty" jsonschema:"comma-separated daily variables (for example temperature_2m_max,temperature_2m_min,precipitation_sum)"`
	Days     int    `json:"days,omitempty" jsonschema:"forecast days 1..16 (default: 3 when no variable is given)"`
	PastDays int    `json:"past_days,omitempty" jsonschema:"include past days 0..92"`
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA time zone or auto (default auto: the place's own zone)"`
	Model    string `json:"model,omitempty" jsonschema:"comma-separated forecast models (for example icon_seamless,gfs_seamless)"`
}

// AirInput is the input for the air tool.
type AirInput struct {
	Location
	Current  string `json:"current,omitempty" jsonschema:"comma-separated current variables (pm10,pm2_5,ozone,uv_index,us_aqi ...)"`
	Hourly   string `json:"hourly,omitempty" jsonschema:"comma-separated hourly variables"`
	Days     int    `json:"days,omitempty" jsonschema:"forecast days 1..7"`
	PastDays int    `json:"past_days,omitempty" jsonschema:"include past days 0..92"`
	Domains  string `json:"domains,omitempty" jsonschema:"auto, cams_europe or cams_global (default auto)"`
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA time zone or auto"`
}

// HistoryInput is the input for the history tool.
type HistoryInput struct {
	Location
	Units
	Start    string `json:"start" jsonschema:"first date YYYY-MM-DD"`
	End      string `json:"end" jsonschema:"last date YYYY-MM-DD"`
	Hourly   string `json:"hourly,omitempty" jsonschema:"comma-separated hourly variables"`
	Daily    string `json:"daily,omitempty" jsonschema:"comma-separated daily variables (default: a daily summary)"`
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA time zone or auto"`
	Model    string `json:"model,omitempty" jsonschema:"comma-separated reanalysis models (era5, ecmwf_ifs ...)"`
}

func registerWeather(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name: "forecast",
		Description: "Weather forecast: current conditions, hourly and daily values. Use it for \"is it raining today?\", \"tomorrow morning's temperature\", \"this week's weather\". " +
			"Give a place name in `place` directly (no geocode call needed) — use an English name or the full administrative name (Seoul, 서울특별시; the short 서울 returns nothing) — or latitude and longitude, or neither to use the configured default location. " +
			"With no variables it returns the current values and the next 3 days. weather_code comes with a Korean text weather_code_text." + attribution,
	}, bin, func(in ForecastInput) (call, error) {
		f := flags{}
		if err := in.Location.apply(&f); err != nil {
			return call{}, err
		}
		in.Units.apply(&f)
		f.str("current", in.Current)
		f.str("hourly", in.Hourly)
		f.str("daily", in.Daily)
		f.num("days", in.Days)
		f.num("past-days", in.PastDays)
		f.str("timezone", in.Timezone)
		f.str("model", in.Model)
		return call{args: append([]string{"forecast"}, f...)}, nil
	})

	register(s, &mcp.Tool{
		Name: "air",
		Description: "Air quality: PM10, PM2.5, ozone, UV index and AQI, current or hourly forecast. Use it for \"is the air bad today?\" or \"fine dust\". " +
			"Place: " + placeHelp + ", or latitude/longitude, or neither for the configured default location. There are no daily variables." + attribution,
	}, bin, func(in AirInput) (call, error) {
		f := flags{}
		if err := in.Location.apply(&f); err != nil {
			return call{}, err
		}
		f.str("current", in.Current)
		f.str("hourly", in.Hourly)
		f.num("days", in.Days)
		f.num("past-days", in.PastDays)
		f.str("domains", in.Domains)
		f.str("timezone", in.Timezone)
		return call{args: append([]string{"air"}, f...)}, nil
	})

	register(s, &mcp.Tool{
		Name: "history",
		Description: "Past weather: reanalysis observations for a date range (start and end, YYYY-MM-DD, both required). Use it for \"what was the weather on ...\" or \"last week's rain\". " +
			"Place: " + placeHelp + ", or latitude/longitude, or neither for the configured default location. Without variables it returns a daily summary." + attribution,
	}, bin, func(in HistoryInput) (call, error) {
		if strings.TrimSpace(in.Start) == "" || strings.TrimSpace(in.End) == "" {
			return call{}, errors.New("start와 end(YYYY-MM-DD)가 필요합니다")
		}
		f := flags{}
		if err := in.Location.apply(&f); err != nil {
			return call{}, err
		}
		in.Units.apply(&f)
		f.str("start", in.Start)
		f.str("end", in.End)
		f.str("hourly", in.Hourly)
		f.str("daily", in.Daily)
		f.str("timezone", in.Timezone)
		f.str("model", in.Model)
		return call{args: append([]string{"history"}, f...)}, nil
	})
}
