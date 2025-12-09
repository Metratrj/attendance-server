param(
    [string]$ServerPort = "8080",
    [string]$User = "testuser",
    [string]$Pass = "password"
)

# Build Client
Write-Host "Building Client..."
dotnet build Client/LoginAttendee/LoginAttendee.csproj -c Debug -v q
if ($LASTEXITCODE -ne 0) { exit 1 }

# Path might vary depending on build, checking common location
$ClientExe = "Client\LoginAttendee\bin\Debug\net10.0-windows\LoginAttendee.exe"

if (-not (Test-Path $ClientExe)) {
    Write-Error "Client EXE not found at $ClientExe"
    exit 1
}

# Run Client
Write-Host "Running Client against localhost:$ServerPort..."
$output = & $ClientExe --user $User --pass $Pass --server "localhost:$ServerPort" --insecure

Write-Host "Output: $output"

try {
    $json = $output | ConvertFrom-Json
    if ($json.success -eq $true) {
        Write-Host "SUCCESS: Login successful, token received."
        exit 0
    } elseif ($json.success -eq $false) {
        Write-Host "FAILURE: Login returned success=false."
        # Don't exit 1, strictly, as the tool worked, just auth failed. But for a test verifying success:
        exit 1
    } else {
         Write-Host "FAILURE: JSON missing 'success' field."
         exit 1
    }
} catch {
    Write-Host "FAILURE: Output is not valid JSON or process failed."
    exit 1
}
