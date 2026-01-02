Go applications
-------------------

This sample application demonstrates how to authenticate with the Infor ION API using OAuth2 in a Go backend application. It uses the `golang.org/x/oauth2` package to handle the OAuth2 flow.

**Configuration**

All credentials and endpoint information are stored in the `ion-api-credentials.json` file. Before running the application, you must populate this file with the correct values for your environment.

```json
{
  "ci": "<Application ClientID>",
  "cs": "<Application Client-Secret>",
  "pu": "<API Gateway's base URI for OAuth2 endpoints>",
  "oa": "<OAuth2 authorization endpoint>",
  "ot": "<OAuth2 token endpoint>",
  "or": "<OAuth2 token revocation endpoint>",
  "saak": "<Service Account AccessKey>",
  "sask": "<Service Account SecretKey>",
  "iu": "<API Gateway's base URI for API endpoints>",
  "ti": "<Tenant Id>"
}
```

The application loads these credentials at startup.

**Obtain tokens**

The application uses the `PasswordCredentialsToken` function to exchange the service account credentials for an access token and a refresh token.

    tok, err := conf.PasswordCredentialsToken(oauth2.NoContext, creds.Saak, creds.Sask)
    if err != nil {
           // handle error
    }

**Create HTTP client and make a request**

Once the tokens are obtained, an HTTP client is created to make authenticated API requests. The `oauth2` package automatically handles adding the `Authorization` header with the access token to each request.

    client := conf.Client(oauth2.NoContext, tok)

    resp, err := client.Get(<Request URL>)
    if err != nil {
           // handle error
    }

_Note:_ The client will automatically use the refresh token to obtain a new access token if the original one has expired.

**Revoke tokens**

When the application no longer needs to make API calls, it's important to revoke the refresh token to invalidate the session. This is a security best practice.

    if tok.RefreshToken != "" {
        err = revokeToken(tok.RefreshToken, "refresh_token", revokeURL, creds.Ci, creds.Cs)
        if err != nil {
            log.Println("Error revoking refresh token:", err)
        }
    }

The `revokeToken` function sends a POST request to the token revocation endpoint to invalidate the refresh token.
