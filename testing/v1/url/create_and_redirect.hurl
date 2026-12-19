# Correct URL should return a short URL ID
POST {{host}}/api/v1/url
{
  "url": "https://nilhiu.live/a/b?x=1&y=2#top"
}
HTTP 201
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.url" == "https://nilhiu.live/a/b?x=1&y=2#top"
jsonpath "$.id" matches /^[a-zA-Z0-9]{7}$/
[Captures]
url_id: jsonpath "$.id"

# See if the short URL redirects correctly
GET {{host}}/{{url_id}}
HTTP 302
[Asserts]
header "Location" == "https://nilhiu.live/a/b?x=1&y=2#top"
