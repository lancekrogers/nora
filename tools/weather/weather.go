// Package weather is the tool that tells Nora the weather.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Obedience-Corp/obey-voice/pkg/voiceapp"
)

// Tool is Nora's worked example of a tool a product ships: a
// name, a description the model chooses it by, its arguments, and a Go
// function. Copy this folder to add one of your own, then list its Tool under
// Tools in internal/product/product.go. (A tool that needs no Go is a YAML file in her tools
// folder; see docs/guide.md.)
//
// It asks Open-Meteo, which is free and needs no key or account. The place
// name is sent to that service; nothing else is.
var Tool = voiceapp.Tool{
	Name:        "weather",
	Description: "Current weather and today's forecast for a place. Use this for any question about weather, temperature, rain, snow or wind, now or today, instead of searching the web.",
	Args: voiceapp.Args{{
		Name:        "place",
		Type:        "string",
		Description: "City or town, for example \"Denver\" or \"Lyon, France\".",
		Required:    true,
	}},
	Timeout: 20 * time.Second,
	Run:     weather,
}

// Where the two questions are asked. Tests point these at a stand-in.
var (
	weatherPlaces   = "https://geocoding-api.open-meteo.com/v1/search"
	weatherForecast = "https://api.open-meteo.com/v1/forecast"
)

// weather answers in one line of plain words, since Nora reads what she is
// given aloud.
func weather(ctx context.Context, args map[string]any) (string, error) {
	asked, _ := args["place"].(string)
	asked = strings.TrimSpace(asked)
	if asked == "" {
		return "", errors.New("no place was given")
	}
	// The place service matches a name, not "name, region": try what was
	// asked, then the part before the first comma.
	names := []string{asked}
	if first, _, cut := strings.Cut(asked, ","); cut && strings.TrimSpace(first) != "" {
		names = append(names, strings.TrimSpace(first))
	}
	var found struct {
		Results []struct {
			Name        string  `json:"name"`
			Admin1      string  `json:"admin1"`
			Country     string  `json:"country"`
			CountryCode string  `json:"country_code"`
			Latitude    float64 `json:"latitude"`
			Longitude   float64 `json:"longitude"`
		} `json:"results"`
	}
	for _, name := range names {
		query := url.Values{"name": {name}, "count": {"1"}, "language": {"en"}, "format": {"json"}}
		if err := weatherGet(ctx, weatherPlaces, query, &found); err != nil {
			return "", err
		}
		if len(found.Results) > 0 {
			break
		}
	}
	if len(found.Results) == 0 {
		return "", fmt.Errorf("no place called %q was found", asked)
	}
	place := found.Results[0]

	// Degrees and speeds the way they are said where the place is.
	degrees, speed := "celsius", "kilometres an hour"
	query := url.Values{
		"latitude":      {fmt.Sprint(place.Latitude)},
		"longitude":     {fmt.Sprint(place.Longitude)},
		"current":       {"temperature_2m,apparent_temperature,weather_code,wind_speed_10m"},
		"daily":         {"temperature_2m_max,temperature_2m_min,precipitation_probability_max,weather_code"},
		"timezone":      {"auto"},
		"forecast_days": {"1"},
	}
	if place.CountryCode == "US" {
		degrees, speed = "fahrenheit", "miles an hour"
		query.Set("temperature_unit", "fahrenheit")
		query.Set("wind_speed_unit", "mph")
	}
	var report struct {
		Current struct {
			Temperature float64 `json:"temperature_2m"`
			FeelsLike   float64 `json:"apparent_temperature"`
			Code        int     `json:"weather_code"`
			Wind        float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Daily struct {
			High []float64 `json:"temperature_2m_max"`
			Low  []float64 `json:"temperature_2m_min"`
			Rain []float64 `json:"precipitation_probability_max"`
			Code []int     `json:"weather_code"`
		} `json:"daily"`
	}
	if err := weatherGet(ctx, weatherForecast, query, &report); err != nil {
		return "", err
	}

	where := place.Name
	for _, part := range []string{place.Admin1, place.Country} {
		if part != "" && part != place.Name {
			where += ", " + part
		}
	}
	now := report.Current
	line := fmt.Sprintf("%s now: %s, %d degrees %s, feels like %d, wind %d %s.",
		where, weatherWords(now.Code), round(now.Temperature), degrees, round(now.FeelsLike), round(now.Wind), speed)
	today := report.Daily
	if len(today.High) > 0 && len(today.Low) > 0 {
		line += fmt.Sprintf(" Today: high %d, low %d", round(today.High[0]), round(today.Low[0]))
		if len(today.Code) > 0 {
			line += ", " + weatherWords(today.Code[0])
		}
		if len(today.Rain) > 0 {
			line += fmt.Sprintf(", %d percent chance of rain or snow", round(today.Rain[0]))
		}
		line += "."
	}
	return line, nil
}

func round(v float64) int { return int(math.Round(v)) }

func weatherGet(ctx context.Context, base string, query url.Values, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("the weather service could not be reached: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the weather service answered %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		return fmt.Errorf("the weather service's answer could not be read: %w", err)
	}
	return nil
}

// weatherWords turns a WMO weather code, which is what the service reports,
// into words.
func weatherWords(code int) string {
	switch {
	case code == 0:
		return "clear"
	case code == 1:
		return "mostly clear"
	case code == 2:
		return "partly cloudy"
	case code == 3:
		return "overcast"
	case code == 45 || code == 48:
		return "fog"
	case code >= 51 && code <= 55:
		return "drizzle"
	case code == 56 || code == 57:
		return "freezing drizzle"
	case code == 61:
		return "light rain"
	case code == 63:
		return "rain"
	case code == 65:
		return "heavy rain"
	case code == 66 || code == 67:
		return "freezing rain"
	case code == 71:
		return "light snow"
	case code == 73:
		return "snow"
	case code == 75:
		return "heavy snow"
	case code == 77:
		return "snow grains"
	case code >= 80 && code <= 82:
		return "rain showers"
	case code == 85 || code == 86:
		return "snow showers"
	case code == 95:
		return "thunderstorm"
	case code == 96 || code == 99:
		return "thunderstorm with hail"
	}
	return "unsettled"
}
