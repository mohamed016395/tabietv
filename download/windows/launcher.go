package main

import (
 "os"
 "os/exec"
 "path/filepath"
)

const url = "https://tabietv-download.vercel.app/web/"

func exists(p string) bool { _, e := os.Stat(p); return e == nil }

func main() {
 pf := os.Getenv("ProgramFiles")
 pf86 := os.Getenv("ProgramFiles(x86)")
 local := os.Getenv("LOCALAPPDATA")
 browsers := []string{
  filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
  filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
  filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
  filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
  filepath.Join(local, "Google", "Chrome", "Application", "chrome.exe"),
 }
 profile := filepath.Join(local, "Tabae")
 for _, b := range browsers {
  if exists(b) {
   cmd := exec.Command(b, "--app="+url, "--user-data-dir="+profile, "--window-size=1280,800")
   if cmd.Start() == nil { return }
  }
 }
 exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
