param(
    [Parameter(Mandatory = $true)]
    [string] $Path,

    [Parameter(Mandatory = $true)]
    [string] $ExpectedVersion
)

$resolvedPath = (Resolve-Path -LiteralPath $Path).Path
$versionInfo = (Get-Item -LiteralPath $resolvedPath).VersionInfo

$expected = [ordered]@{
    CompanyName      = "UnRen-Go Project"
    FileDescription  = "UnRen-Go - Ren'Py Game Utility"
    FileVersion      = $ExpectedVersion
    InternalName     = "unren-go"
    LegalCopyright   = "Copyright (C) 2026 UnRen-Go contributors"
    OriginalFilename = "unren-go.exe"
    ProductName      = "UnRen-Go"
    ProductVersion   = $ExpectedVersion
    Comments         = "Cross-platform Ren'Py game utility"
}

$failed = $false
foreach ($entry in $expected.GetEnumerator()) {
    $actual = [string]$versionInfo.($entry.Key)
    if ($actual -ne $entry.Value) {
        Write-Error ("{0}: expected '{1}', got '{2}'" -f $entry.Key, $entry.Value, $actual)
        $failed = $true
    } else {
        Write-Host ("PASS {0}: {1}" -f $entry.Key, $actual)
    }
}

if ($failed) {
    throw "Windows VERSIONINFO validation failed for $resolvedPath"
}

Write-Host "Windows Explorer file details are present."
