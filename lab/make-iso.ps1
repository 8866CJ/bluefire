# Windows PowerShell 5.1: build an ISO from a folder with the built-in IMAPI2 COM API.
param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Out, [string]$Label = 'BFSETUP')
$ErrorActionPreference = 'Stop'
$fsi = New-Object -ComObject IMAPI2FS.MsftFileSystemImage
$fsi.FileSystemsToCreate = 3   # ISO 9660 + Joliet
$fsi.VolumeName = $Label
$fsi.FreeMediaBlocks = 0   # no media size limit (default is a 700 MB CD; installers\ is bigger)
$fsi.Root.AddTree($Source, $false)
$img = $fsi.CreateResultImage()
Add-Type -TypeDefinition @'
using System; using System.IO; using System.Runtime.InteropServices.ComTypes;
public static class IsoWriter {
  public static void Write(object stream, string path, int blockSize, int blocks) {
    IStream s = (IStream)stream; byte[] buf = new byte[blockSize];
    using (FileStream fs = File.Create(path)) { for (int i = 0; i < blocks; i++) { s.Read(buf, blockSize, IntPtr.Zero); fs.Write(buf, 0, blockSize); } }
  }
}
'@
[IsoWriter]::Write($img.ImageStream, $Out, $img.BlockSize, $img.TotalBlocks)
