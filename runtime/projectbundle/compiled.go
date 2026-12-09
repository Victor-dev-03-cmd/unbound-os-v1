package projectbundle

import (
 "path/filepath"
 "regexp"
)

var flatName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}\.(py|c|cpp|h|hpp)$`)

// Adapter chooses a fixed project toolchain from the selected source file.
func Adapter(entry string) string {
 if !flatName.MatchString(entry){return ""}
 switch filepath.Ext(entry){case ".py":return "python-project";case ".c":return "c-project";case ".cpp":return "cpp-project"};return ""
}

// Includes selects the extensions for this project mode, before name validation.
func Includes(entry,name string)bool{
 switch Adapter(entry){
 case "python-project":return filepath.Ext(name)==".py"
 case "c-project":return filepath.Ext(name)==".c"||filepath.Ext(name)==".h"
 case "cpp-project":return filepath.Ext(name)==".cpp"||filepath.Ext(name)==".h"||filepath.Ext(name)==".hpp"
 };return false
}
func ValidProjectName(entry,name string)bool{return flatName.MatchString(name)&&Includes(entry,name)}
