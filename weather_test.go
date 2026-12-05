package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// standInWeather answers both of the tool's questions from a test server and
// records what was asked.
func standInWeather(t *testing.T, places map[string]string, forecast string) *[]string {
	t.Helper()
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+"?"+r.URL.RawQuery)
		switch r.URL.Path {
		case "/places":
			body, ok := places[r.URL.Query().Get("name")]
			if !ok {
				body = `{}`
			}
			_, _ = io.WriteString(w, body)
		case "/forecast":
			_, _ = io.WriteString(w, forecast)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	oldPlaces, oldForecast := weatherPlaces, weatherForecast
	weatherPlaces, weatherForecast = server.URL+"/places", server.URL+"/forecast"
	t.Cleanup(func() { weatherPlaces, weatherForecast = oldPlaces, oldForecast })
	return &asked
}

const lyonForecast = `{"current":{"temperature_2m":11.6,"apparent_temperature":9.2,"weather_code":61,"wind_speed_10m":14.4},
"daily":{"temperature_2m_max":[13.4],"temperature_2m_min":[6.5],"precipitation_probability_max":[80],"weather_code":[63]}}`

func TestWeatherSaysTheWeatherInWords(t *testing.T) {
	standInWeather(t, map[string]string{
		"Lyon": `{"results":[{"name":"Lyon","admin1":"Auvergne-Rhône-Alpes","country":"France","country_code":"FR","latitude":45.75,"longitude":4.85}]}`,
	}, lyonForecast)
	got, err := weather(context.Background(), map[string]any{"place": "Lyon, France"})
	if err != nil {
		t.Fatal(err)
	}
	want := "Lyon, Auvergne-Rhône-Alpes, France now: light rain, 12 degrees celsius, feels like 9, wind 14 kilometres an hour. Today: high 13, low 7, rain, 80 percent chance of rain or snow."
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestWeatherUsesFahrenheitInTheUnitedStates(t *testing.T) {
	asked := standInWeather(t, map[string]string{
		"Denver": `{"results":[{"name":"Denver","admin1":"Colorado","country":"United States","country_code":"US","latitude":39.74,"longitude":-104.98}]}`,
	}, lyonForecast)
	got, err := weather(context.Background(), map[string]any{"place": "Denver"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "degrees fahrenheit") || !strings.Contains(got, "miles an hour") {
		t.Errorf("not in the units used there: %s", got)
	}
	last := (*asked)[len(*asked)-1]
	if !strings.Contains(last, "temperature_unit=fahrenheit") || !strings.Contains(last, "wind_speed_unit=mph") {
		t.Errorf("the forecast was not asked for in those units: %s", last)
	}
}

func TestWeatherReportsWhatWentWrong(t *testing.T) {
	standInWeather(t, nil, lyonForecast)
	if _, err := weather(context.Background(), map[string]any{"place": "Nowhereville"}); err == nil || !strings.Contains(err.Error(), "Nowhereville") {
		t.Errorf("an unknown place: %v", err)
	}
	if _, err := weather(context.Background(), map[string]any{}); err == nil {
		t.Error("no place given was not an error")
	}
}

func TestNoraShipsTheWeatherTool(t *testing.T) {
	tools := nora().Tools
	if len(tools) != 1 || tools[0].Name != "weather" || tools[0].Run == nil {
		t.Fatalf("Nora's tools: %+v", tools)
	}
}
