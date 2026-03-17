$ErrorActionPreference = "Stop"

$process = Start-Process -FilePath ".\tmp_app" -PassThru -NoNewWindow
Write-Host "Server started with PID $($process.Id), waiting 2 seconds..."
Start-Sleep -Seconds 2

try {
    Write-Host "================== REGISTER =================="
    $body = @{
        name     = "John Doe"
        email    = "john.doe$([guid]::NewGuid().ToString().Substring(0,8))@example.com"
        password = "secretpassword"
        id_role  = 1
        status   = "active"
    } | ConvertTo-Json

    $registerResp = Invoke-RestMethod -Uri "http://localhost:8080/api/auth/register" -Method Post -ContentType "application/json" -Body $body
    Write-Host "Register Response:"
    $registerResp | ConvertTo-Json -Depth 5

    Write-Host "================== LOGIN =================="
    $loginBody = @{
        email    = $registerResp.data.email
        password = "secretpassword"
    } | ConvertTo-Json

    $loginResp = Invoke-RestMethod -Uri "http://localhost:8080/api/auth/login" -Method Post -ContentType "application/json" -Body $loginBody
    Write-Host "Login Response:"
    $loginResp | ConvertTo-Json -Depth 5

    Write-Host "TESTS PASSED SUCCESSFULLY!"

} catch {
    Write-Host "ERROR occurred: $_"
    # Show inner exception if any
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $reader.ReadToEnd()
    }
} finally {
    Write-Host "Stopping server..."
    Stop-Process -Id $process.Id -Force
}
