package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2/clientcredentials"
)

func LoadEnv() {
	godotenv.Load()
}

func GetClient() (*spotify.Client, error) {
	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("Spotify credentials not set.\n  Add to .env file:\n  SPOTIFY_CLIENT_ID=your_id\n  SPOTIFY_CLIENT_SECRET=your_secret\n\n  Get them at: https://developer.spotify.com/dashboard")
	}

	config := &clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     spotifyauth.TokenURL,
	}

	token, err := config.Token(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate with Spotify: %w", err)
	}

	httpClient := &http.Client{
		Transport: &roundTripperWithToken{token: token.AccessToken},
	}

	client := spotify.New(httpClient)
	return client, nil
}

type roundTripperWithToken struct {
	token string
}

func (rt *roundTripperWithToken) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+rt.token)
	return http.DefaultTransport.RoundTrip(req)
}
