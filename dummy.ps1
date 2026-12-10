# Dummy PowerShell script that prints sample data

# Greeting
$message = "Hello, World!"
Write-Host $message

# Current date and time
$now = Get-Date
Write-Host "Date: $($now.ToString('yyyy-MM-dd'))"
Write-Host "Time: $($now.ToString('HH:mm:ss'))"

# Some dummy data
$items = @("apple", "banana", "cherry")
foreach ($item in $items) {
    Write-Host "Item: $item"
}
