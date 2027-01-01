# Muninn

## Environment Variables

> [!note] Security
> All environment variables can be replaced with _FILE variations.
> Storing a path to a secret file instead of providing the value directly
> through the environment.

### General

| Variable                | Required | Description                                                       |
| ----------------------- | -------- | ----------------------------------------------------------------- |
| MN_PUBLIC_URL           | Yes      | The public url including scheme for this Muninn instance.         |
| MN_PORT                 | No       | The port to serve the HTTP server on. Default `8080`              |
| MN_DATA_DIR             | No       | The directory where Muninn stores its data. Default `/data`       |
| MN_BODY_CHARACTER_LIMIT | No       | The character limit for the body of a notification. Default `500` |

### Push Notifications

| Variable              | Required | Description                                                      |
| --------------------- | -------- | ---------------------------------------------------------------- |
| MN_VAPID_PRIVATE_KEY  | No*      | The private VAPID key to use for WebPush Notifications.          |
| MN_VAPID_PUBLIC_KEY   | No*      | The public VAPID key to use for WebPush Notifications.           |
| MN_PUSH_SUBSCRIBER    | Yes      | An email / web address identifing you for WebPush Notifications. |

### OIDC

| Variable              | Required | Description                                                      |
| --------------------- | -------- | ---------------------------------------------------------------- |
| MN_OIDC_ISSUER_URL    | Yes      | The URL of the OIDC issuer.                                      |
| MN_OIDC_CLIENT_ID     | Yes      | The Client ID of Muninn for the OIDC issuer.                     |
| MN_OIDC_CLIENT_SECRET | Yes      | The Client Secret for Muninn for the OIDC issuer.                |
| MN_SESSION_TTL        | No       | How long Auth tokens exist for in seconds. Default `3600`        |