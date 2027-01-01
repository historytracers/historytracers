#
# Install PIPER:
#   pip3 install piper-tts
#
# When Windows blocks the script, run it with:
#   powershell -ExecutionPolicy Bypass -File .\ht_tts.ps1 FILE_NAME_en-US

$ErrorActionPreference = 'Stop'

function Test-HtCommand([string]$Name) {
    return [bool](Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue)
}

# Python is "python3" on Linux and macOS, and usually "python" or "py" on
# Windows, where "python3" can be only a shortcut to the Microsoft Store.
function Get-HtPython {
    # A command that fails here is not an error: the next one is tried.
    $ErrorActionPreference = 'Continue'
    foreach ($name in 'python3', 'python', 'py') {
        if (Test-HtCommand $name) {
            & $name -c 'import sys; sys.exit(sys.version_info[0] != 3)' 2>&1 | Out-Null
            if ($LASTEXITCODE -eq 0) {
                return $name
            }
        }
    }
    Write-Host 'Error: Python 3 was not found.'
    exit 1
}

# PowerShell does not stop when a program fails, so the exit code is checked.
function Invoke-HtProgram([string]$Name, [string[]]$Arguments) {
    & $Name @Arguments
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Error: $Name failed with exit code $LASTEXITCODE"
        exit $LASTEXITCODE
    }
}

# Creates the directory when it is missing, and tells if it is empty.
function Test-HtEmptyDirectory([string]$Directory) {
    if (-not (Test-Path -LiteralPath $Directory -PathType Container)) {
        Write-Host "Creating directory: $Directory"
        New-Item -ItemType Directory -Path $Directory | Out-Null
        return $true
    }
    return @(Get-ChildItem -LiteralPath $Directory -Force).Count -eq 0
}

function Save-HtModels {
    $voices = @(
        'en_US-amy-medium'
        'en_US-lessac-medium'
        'es_ES-sharvard-medium'
        'es_ES-davefx-medium'
        'pt_BR-faber-medium'
    )
    foreach ($voice in $voices) {
        Invoke-HtProgram $python @('-m', 'piper.download_voices', $voice)
    }

    Move-Item -Path '*.onnx*' -Destination 'models' -Force
}

# English and Spanish have two voices, which are used alternately. The file
# .ht_tts_<language> stores the next one.
function Select-HtModel([string]$Language) {
    if ($Language -eq 'pt-BR') {
        return 'pt_BR-faber-medium'
    }

    $file = ".ht_tts_$Language"
    $selector = ''
    if (Test-Path -LiteralPath $file) {
        $selector = "$(Get-Content -LiteralPath $file -TotalCount 1)".Trim()
    }

    if ($Language -eq 'es-ES') {
        $default, $other = 'es_ES-sharvard-medium', 'es_ES-davefx-medium'
    } else {
        $default, $other = 'en_US-lessac-medium', 'en_US-amy-medium'
    }

    if ($selector -eq $other) {
        $model, $next = $other, $default
    } else {
        $model, $next = $default, $other
    }
    Set-Content -LiteralPath $file -Value $next -Encoding Ascii
    return $model
}

function Select-HtLanguage([string]$Name) {
    if ($Name -cmatch '[_-](en-US|es-ES|pt-BR)$') {
        return $Matches[1]
    }
    return ''
}

function Convert-HtText([string]$InputFile) {
    $output = $InputFile -creplace '\.txt$', ''

    $language = Select-HtLanguage $output
    if (-not $language) {
        Show-HtError
    }

    $model = Select-HtModel $language

    Write-Host "Using Model $model to create $output.wav"

    Invoke-HtProgram $python @('-m', 'piper', '-m', "./models/$model", '-f', "$output.wav", '--input-file', $InputFile)
    Invoke-HtProgram 'ffmpeg' @('-i', "$output.wav", "$output.ogg")
}

function Show-HtError {
    Write-Host @'
Please specify an input filename with a language suffix (_pt-BR, _es-ES, _en-US).

Supported patterns:
  UUID_en-US
  UUID_UUID_en-US

The .txt extension is also accepted:
  UUID_en-US.txt
  UUID_UUID_en-US.txt

Example:

.\ht_tts.ps1 FILE_NAME_en-US
'@
    exit 1
}

# Without this, Python on Windows does not read the texts as UTF-8 and the
# accented letters are pronounced wrongly.
$previousUtf8 = $env:PYTHONUTF8
$env:PYTHONUTF8 = '1'
try {
    $python = Get-HtPython

    if (Test-HtEmptyDirectory 'models') {
        Save-HtModels
    }

    if ($args.Count -ne 1) {
        Show-HtError
    }

    Convert-HtText $args[0]
} finally {
    $env:PYTHONUTF8 = $previousUtf8
}
