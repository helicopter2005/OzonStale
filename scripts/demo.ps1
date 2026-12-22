param([switch]$SeedOnly, [switch]$Pause)
$ErrorActionPreference = 'Stop'
$base = 'http://localhost:8080'

function Send-DemoRequest($path, $data, $headers = @{}) {
    $body = ConvertTo-Json -InputObject $data -Depth 5 -Compress
    Invoke-RestMethod "$base/$path" -Method Post -ContentType 'application/json' -Body $body -Headers $headers
}

function Show-DemoCatalog {
    $catalog = Invoke-RestMethod "$base/products?category=demo-dairy"
    $catalog.products | Format-Table sku, price, quantity, available | Out-Host
    $ttl = docker exec redis redis-cli TTL catalog:category:demo-dairy
    if ($LASTEXITCODE -ne 0 -or [int]$ttl -lt 0) { throw 'Redis key missing. Check Darkstore config and docker compose logs darkstore.' }
    Write-Host "Redis catalog:category:demo-dairy TTL = $ttl s"
}

$products = @(
    @{sku='demo-milk'; name='Milk'; category='demo-dairy'; price=90; quantity=100; isActive=$true}
    @{sku='demo-cheese'; name='Cheese'; category='demo-dairy'; price=250; quantity=50; isActive=$true}
    @{sku='demo-bread'; name='Bread'; category='demo-bakery'; price=45; quantity=80; isActive=$true}
)
$null = Send-DemoRequest products @{products=$products}
$couriers = (Invoke-RestMethod "$base/couriers").couriers
if ('Demo Courier' -notin $couriers.name) {
    $null = Send-DemoRequest couriers @{name='Demo Courier'}
}
Write-Host 'Seed complete. Existing SKUs keep their stock.'
if ($SeedOnly) { return }

Show-DemoCatalog
Start-Sleep 2
Show-DemoCatalog
docker exec redis redis-cli --raw GET catalog:category:demo-dairy
if ($Pause) { $null = Read-Host 'Inspect RedisInsight, then press Enter to order' }

if ('idle' -notin (Invoke-RestMethod "$base/couriers").couriers.status) { throw 'No idle couriers' }
$user = @{'X-User-ID'='demo-user'}
$headers = $user + @{'Idempotency-Key'=[guid]::NewGuid().ToString()}
$order = (Send-DemoRequest orders @{address='Demo street 1'; items=@(@{sku='demo-milk'; qty=1})} $headers).order
Write-Host "Order $($order.id) $($order.status)"
if (!$order.id -or $order.status -eq 'cancelled') { throw 'Order failed. Check demo-milk stock.' }

$delivery = $null
for ($i=0; $i -lt 30 -and !$delivery; $i++) {
    Start-Sleep 1
    foreach ($courier in (Invoke-RestMethod "$base/couriers").couriers) {
        if ($courier.status -ne 'busy') { continue }
        $auth = @{'X-Courier-ID'=$courier.id}
        try { $current = (Invoke-RestMethod "$base/couriers/me/delivery" -Headers $auth).delivery }
        catch { if ($_.Exception.Response.StatusCode -eq 404) { continue }; throw }
        if ($current.orderId -eq $order.id) { $delivery = $current; break }
    }
}
if (!$delivery.id) { throw "No delivery found for $($order.id). Check dispatch logs." }
Write-Host "Delivery $($delivery.id), courier $($courier.name). Check order.events and delivery.events."
if ($Pause) { $null = Read-Host 'Inspect Kafka UI, then press Enter to deliver' }
$null = Send-DemoRequest "deliveries/$($delivery.id)/deliver" @{} $auth
for ($i=0; $i -lt 30; $i++) {
    Start-Sleep 1
    $status = (Invoke-RestMethod "$base/orders/$($order.id)" -Headers $user).order.status
    if ($status -eq 'delivered') {
        Write-Host "Order $($order.id) delivered"
        Show-DemoCatalog
        return
    }
}
throw "Order $($order.id) still $status. Check delivery.events and order logs."
