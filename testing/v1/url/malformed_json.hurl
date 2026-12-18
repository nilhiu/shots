# Malformed requests should return 400 Bad Request
POST {{host}}/api/v1/url
```
{ "url": "
```
HTTP 400
