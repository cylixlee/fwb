$ErrorActionPreference = 'Stop'
# Without this, PowerShell serializes progress records to stderr as CLIXML
# whenever a stream is redirected, which pollutes the build log.
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8
