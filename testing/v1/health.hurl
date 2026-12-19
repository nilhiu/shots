# Should always return {"status": "ok"}
GET {{host}}/api/v1/health
HTTP 200
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.status" == "ok"
