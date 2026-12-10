param(
    [Parameter(Mandatory = $true)]
    [string] $Path,

    [Parameter(Mandatory = $true)]
    [string] $ExpectedVersion
)

$resolvedPath = (Resolve-Path -LiteralPath $Path).Path
$expectedFilename = [System.IO.Path]::GetFileName($resolvedPath)
$versionInfo = (Get-Item -LiteralPath $resolvedPath).VersionInfo

$expected = [ordered]@{
    CompanyName      = "UnRen-Go Project"
    FileDescription  = "UnRen-Go Portable RPYC/RPYMC Decompiler"
    FileVersion      = $ExpectedVersion
    InternalName     = "rpycdec"
    LegalCopyright   = "Copyright (C) 2026 UnRen-Go contributors"
    OriginalFilename = $expectedFilename
    ProductName      = "UnRen-Go RPYC Decoder"
    ProductVersion   = $ExpectedVersion
    Comments         = "Standalone Ren'Py RPYC/RPYMC decompiler"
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
    throw "Windows rpycdec VERSIONINFO validation failed for $resolvedPath"
}

Write-Host "Windows rpycdec Explorer file details are present."
