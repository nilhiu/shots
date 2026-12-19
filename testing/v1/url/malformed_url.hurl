# Non-HTTP(S) "url" should return 400 Bad Request
POST {{host}}/api/v1/url
{
  "url": "shots://not-an-web-url"
}
HTTP 400
