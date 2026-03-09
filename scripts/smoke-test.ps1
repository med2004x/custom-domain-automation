$registered = Invoke-RestMethod -Method Post -Uri "http://localhost:8090/domains" -ContentType "application/json" -Body '{"tenant_id":"tenant-atlas","hostname":"shop.atlas.example"}'
Invoke-RestMethod -Method Post -Uri "http://localhost:8090/domains/$($registered.domain.id)/dns-proof" -ContentType "application/json" -Body "{""value"":""$($registered.domain.verification_value)""}" | Out-Null
Start-Sleep -Seconds 2
Invoke-RestMethod -Uri "http://localhost:8090/domains/$($registered.domain.id)" | ConvertTo-Json -Depth 8
