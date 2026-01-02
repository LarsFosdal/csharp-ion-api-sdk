package main

import (
	"encoding/json"
	"golang.org/x/oauth2"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"fmt"
	"net/url"
	"context"
	"flag"
)

// IonApiCredentials matches the structure of the JSON credentials file
type IonApiCredentials struct {
	Ci   string `json:"ci"`
	Cs   string `json:"cs"`
	Pu   string `json:"pu"`
	Oa   string `json:"oa"`
	Ot   string `json:"ot"`
	Or   string `json:"or"`
	Saak string `json:"saak"`
	Sask string `json:"sask"`
	Iu   string `json:"iu"`
	Ti   string `json:"ti"`
}

// loadCredentials reads and parses the credentials file
func loadCredentials(file string) (IonApiCredentials, error) {
	var creds IonApiCredentials
	jsonFile, err := os.Open(file)
	if err != nil {
		return creds, err
	}
	defer jsonFile.Close()

	byteValue, err := ioutil.ReadAll(jsonFile)
	if err != nil {
		return creds, err
	}
	if err := json.Unmarshal(byteValue, &creds); err != nil {
		return creds, err
	}
	return creds, nil
}

func main() {
	credentialsPath := flag.String("creds", "ion-api-credentials.json.example", "Path to the credentials file")
	flag.Parse()

	println("Loading credentials...")
	creds, err := loadCredentials(*credentialsPath)
	if err != nil {
		log.Fatalf("Failed to load credentials from %s: %v", *credentialsPath, err)
	}

	println("Getting OAuth 2.0 token...")
	conf := &oauth2.Config{
		ClientID:     creds.Ci,
		ClientSecret: creds.Cs,
		Scopes:       []string{""},
		Endpoint: oauth2.Endpoint{
			AuthURL:  path.Join(creds.Pu, creds.Oa),
			TokenURL: path.Join(creds.Pu, creds.Ot),
		},
	}

	tok, err := conf.PasswordCredentialsToken(context.Background(), creds.Saak, creds.Sask)
	if err != nil {
		log.Fatal(err)
	}
	println("Received token: ", tok.TokenType, tok.AccessToken)

	println("Making API test query...")
	apiUrl := path.Join(creds.Iu, creds.Ti, "/M3/m3api-rest/execute/MMS200MI/GetServerTime")
	req, err := http.NewRequest("GET", apiUrl, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("Accept", "application/json")

	client := conf.Client(context.Background(), tok)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	} else {
		data, err := readAllData(resp)
		if err != nil {
			log.Fatal(err)
		}
		println("Test response: ", len(string(data)))
	}

	if tok.RefreshToken != "" {
		println("Revoking refresh token...")
		revokeURL := path.Join(creds.Pu, creds.Or)
		err = revokeToken(tok.RefreshToken, "refresh_token", revokeURL, creds.Ci, creds.Cs)
		if err != nil {
			log.Println("Error revoking refresh token:", err)
		}
	}

	println("Done.")
}

func readAllData(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return ioutil.ReadAll(resp.Body)
}

func revokeToken(token string, tokenType string, revokeURL string, clientID string, clientSecret string) error {
	client := &http.Client{}
	data := url.Values{}
	data.Set("token", token)
	data.Set("token_type_hint", tokenType)

	req, err := http.NewRequest("POST", revokeURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, clientSecret)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Printf("Failed to read response body while revoking token. Status: %s", resp.Status)
			return fmt.Errorf("failed to revoke token: %s", resp.Status)
		}
		log.Printf("Failed to revoke token. Status: %s, Body: %s", resp.Status, string(body))
		return fmt.Errorf("failed to revoke token: %s", resp.Status)
	}

	println("Successfully revoked token:", tokenType)
	return nil
}