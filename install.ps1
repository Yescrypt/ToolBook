# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# One-line installer for Windows (PowerShell 5.1 or 7):
#
#   irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
#
# Downloads the latest release, checks its SHA-256 against the release's SHA256SUMS,
# installs it to %LOCALAPPDATA%\ToolBook, adds it to your PATH, creates a Start Menu
# shortcut and starts ToolBook. Your data (%AppData%\ToolBook) is never touched.
#
# Options (set before running, e.g.  $env:TOOLBOOK_NO_START = '1'):
#   TOOLBOOK_VERSION      install this version instead of the latest (e.g. 0.1.0)
#   TOOLBOOK_DIR          install folder (default %LOCALAPPDATA%\ToolBook)
#   TOOLBOOK_NO_START     do not start ToolBook at the end
#   TOOLBOOK_NO_PATH      do not touch PATH
#   TOOLBOOK_NO_SHORTCUT  do not create the Start Menu shortcut
#   TOOLBOOK_DESKTOP      also create a Desktop shortcut
#   TOOLBOOK_ASSET        asset suffix (default windows_amd64.exe) - for testing only

function Install-ToolBook {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'   # Windows PowerShell 5.1 downloads are very slow with the progress bar
    try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12 } catch { }

    $repo   = 'Yescrypt/ToolBook'
    $suffix = if ($env:TOOLBOOK_ASSET) { $env:TOOLBOOK_ASSET } else { 'windows_amd64.exe' }
    $isExe  = $suffix.EndsWith('.exe')
    $dir    = if ($env:TOOLBOOK_DIR) { $env:TOOLBOOK_DIR } else { Join-Path $env:LOCALAPPDATA 'ToolBook' }
    $exeName = if ($isExe) { 'toolbook.exe' } else { 'toolbook' }
    $exe    = Join-Path $dir $exeName

    Write-Host ''
    Write-Host ' _____           _ ____              _    ' -ForegroundColor Magenta
    Write-Host '|_   _|__   ___ | | __ )  ___   ___ | | __' -ForegroundColor Magenta
    Write-Host '  | |/ _ \ / _ \| |  _ \ / _ \ / _ \| |/ /' -ForegroundColor Magenta
    Write-Host '  | | (_) | (_) | | |_) | (_) | (_) |   < ' -ForegroundColor Magenta
    Write-Host '  |_|\___/ \___/|_|____/ \___/ \___/|_|\_\' -ForegroundColor Magenta
    Write-Host '  Local, copy-only command reference for pentest & CLI tools' -ForegroundColor DarkGray
    Write-Host '  by Omadbek Xusanboyev / Yescrypt  -  MIT  -  authorized use only' -ForegroundColor DarkGray
    Write-Host ''

    if ($isExe -and -not [Environment]::Is64BitOperatingSystem) {
        throw 'ToolBook needs a 64-bit version of Windows.'
    }

    # 1/4 - which version
    Write-Host '[1/4] ' -ForegroundColor Cyan -NoNewline; Write-Host 'Finding the release'
    $tag = $env:TOOLBOOK_VERSION
    if (-not $tag) {
        # github.com/.../releases/latest just 302-redirects to the tagged release
        # page - following that costs nothing against GitHub's API rate limit,
        # unlike api.github.com (60 req/hour per IP, easy to exhaust behind a
        # shared/NAT connection). Try that first and fall back to the API.
        try {
            $req = [Net.HttpWebRequest]::Create("https://github.com/$repo/releases/latest")
            $req.AllowAutoRedirect = $false
            $req.UserAgent = 'ToolBook-installer'
            try { $resp = $req.GetResponse() } catch [Net.WebException] { $resp = $_.Exception.Response }
            $loc = if ($resp) { $resp.Headers['Location'] } else { $null }
            if ($resp) { $resp.Close() }
            if ($loc) { $tag = ($loc.TrimEnd('/') -split '/')[-1] }
        } catch { }
        if (-not $tag) {
            try {
                $tag = (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest" -Headers @{ 'User-Agent' = 'ToolBook-installer' }).tag_name
            } catch {
                throw "Could not read the latest release from GitHub ($($_.Exception.Message)). Check your internet connection; if there is no release yet, build from source: https://github.com/$repo#-build-from-source"
            }
        }
    }
    $version = $tag.TrimStart('v')
    $asset   = "toolbook_${version}_$suffix"
    $base    = "https://github.com/$repo/releases/download/v$version"
    Write-Host "      version $version" -ForegroundColor Green

    # 2/4 - download and verify
    Write-Host '[2/4] ' -ForegroundColor Cyan -NoNewline; Write-Host 'Downloading and verifying'
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("toolbook-install-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    try {
        $file = Join-Path $tmp $asset
        $sums = Join-Path $tmp 'SHA256SUMS'
        try {
            Invoke-WebRequest "$base/$asset" -OutFile $file -UseBasicParsing
            Invoke-WebRequest "$base/SHA256SUMS" -OutFile $sums -UseBasicParsing
        } catch {
            throw "Download failed ($($_.Exception.Message)). Is version $version published? https://github.com/$repo/releases"
        }
        $line = Get-Content $sums | Where-Object { ($_ -split '\s+')[-1] -eq $asset } | Select-Object -First 1
        if (-not $line) { throw "SHA256SUMS has no entry for $asset - not installing." }
        $want = (($line -split '\s+')[0]).ToLower()
        $got  = (Get-FileHash $file -Algorithm SHA256).Hash.ToLower()
        if ($got -ne $want) { throw "Checksum mismatch for $asset - the download was discarded. Do not run it." }
        Write-Host '      checksum OK' -ForegroundColor Green

        # 3/4 - install
        Write-Host '[3/4] ' -ForegroundColor Cyan -NoNewline; Write-Host "Installing to $dir"
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        if (Test-Path $exe) {
            $running = Get-Process -Name 'toolbook' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }
            if ($running) {
                Write-Host '      ToolBook is running - closing it to update' -ForegroundColor Yellow
                $running | Stop-Process -Force
                Start-Sleep -Seconds 1
            }
        }
        Move-Item -Force $file $exe
        if ($isExe) { Copy-Item -Force $exe (Join-Path $dir 'tbook.exe') }   # short alias
        Write-Host "      installed $exe" -ForegroundColor Green
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    # 4/4 - PATH and shortcuts
    Write-Host '[4/4] ' -ForegroundColor Cyan -NoNewline; Write-Host 'Making it easy to start'
    $onPath = $true
    if (-not $env:TOOLBOOK_NO_PATH) {
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if ((($userPath -split ';') -notcontains $dir)) {
            [Environment]::SetEnvironmentVariable('Path', (($userPath.TrimEnd(';')) + ';' + $dir).TrimStart(';'), 'User')
            Write-Host '      added to your PATH (open a NEW terminal to use the "toolbook" command)' -ForegroundColor Green
            $onPath = $false
        }
    }
    if ($isExe) {
        $targets = @()
        if (-not $env:TOOLBOOK_NO_SHORTCUT) { $targets += (Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\ToolBook.lnk') }
        if ($env:TOOLBOOK_DESKTOP) { $targets += (Join-Path ([Environment]::GetFolderPath('Desktop')) 'ToolBook.lnk') }
        foreach ($path in $targets) {
            try {
                $sh = New-Object -ComObject WScript.Shell
                $lnk = $sh.CreateShortcut($path)
                $lnk.TargetPath = $exe
                $lnk.Arguments = 'start --app'
                $lnk.WindowStyle = 7
                $lnk.WorkingDirectory = $dir
                $lnk.Description = 'ToolBook - local command reference'
                $lnk.Save()
                Write-Host "      shortcut: $path" -ForegroundColor Green
            } catch {
                Write-Host "      could not create the shortcut $path ($($_.Exception.Message))" -ForegroundColor Yellow
            }
        }
    }

    $line = '------------------------------------------------------------'
    Write-Host ''
    Write-Host $line -ForegroundColor DarkGray
    Write-Host '  ToolBook is ready.' -ForegroundColor Green
    Write-Host ''
    Write-Host '  Start it:        ' -NoNewline; Write-Host 'toolbook' -ForegroundColor Green -NoNewline; Write-Host '   (or Start Menu -> ToolBook, or double-click toolbook.exe)' -ForegroundColor DarkGray
    Write-Host '  Then open:       ' -NoNewline; Write-Host 'http://127.0.0.1:7777' -ForegroundColor Cyan -NoNewline; Write-Host '   (it opens by itself)' -ForegroundColor DarkGray
    Write-Host '  Stop it:         close its window, or press Ctrl+C in it'
    Write-Host '  Update later:    run the same install command again' -NoNewline; Write-Host '   (your data is kept)' -ForegroundColor DarkGray
    Write-Host '  Your data:       %AppData%\ToolBook'
    Write-Host '  All commands:    ' -NoNewline; Write-Host 'toolbook help' -ForegroundColor Green -NoNewline; Write-Host '   (or inside the app -> Settings -> Help)' -ForegroundColor DarkGray
    Write-Host $line -ForegroundColor DarkGray
    Write-Host ''

    if (-not $env:TOOLBOOK_NO_START) {
        Write-Host 'Starting ToolBook in a new window...' -ForegroundColor Cyan
        Start-Process -FilePath $exe -WorkingDirectory $dir
    }
}

try { Install-ToolBook } catch {
    Write-Host ''
    Write-Host "ToolBook was NOT installed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host ''
}
