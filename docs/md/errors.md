# API Error Codes

| Code                  | Description                                                        |
|---------------------- |--------------------------------------------------------------------|
| BAD_REQUEST           | The request sent was invalid or malformed.                         |
| KNOX_IS_SEALED        | The server is currently sealed/locked and cannot process requests. |
| KNOX_INVALID_TOKEN    | The provided administrator token is incorrect or expired.          |
| KNOX_INVALID_AES_KEY  | The provided AES key does not meet requirements or is invalid.     |
| KNOX_INVALID_HMAC_KEY | The provided HMAC key does not meet requirements or is invalid.    |
