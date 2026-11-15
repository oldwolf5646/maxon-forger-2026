//! Windows registry read helpers for Maxon Forger 2026.

pub const APP_KEY: &str = "Software\\Maxon\\Maxon Forger 2026";
pub const UNINSTALL_KEY: &str = "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\Maxon Forger 2026";

pub struct RegValue<'a> {
    pub name: &'a str,
    pub value: String,
}

pub fn app_key_values() -> Vec<RegValue<'static>> {
    vec![
        RegValue { name: "InstallPath", value: format!("%PROGRAMFILES%\\Maxon Forger 2026") },
        RegValue { name: "Version",     value: String::from("v2.3.26") },
        RegValue { name: "Channel",     value: String::from("lts") },
    ]
}

pub fn uninstall_strings() -> Vec<RegValue<'static>> {
    vec![
        RegValue { name: "DisplayName",     value: String::from("Maxon Forger 2026") },
        RegValue { name: "Publisher",       value: String::from("Maxon") },
        RegValue { name: "UninstallString", value: format!("\"%PROGRAMFILES%\\Maxon Forger 2026\\uninstall.exe\"") },
    ]
}
