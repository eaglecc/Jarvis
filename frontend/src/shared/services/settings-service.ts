import {
  SettingsFacade,
  type SaveProviderInput,
  type SettingsView,
} from "../../../bindings/jarvis/internal/transport/wails";

export function getSettings(): Promise<SettingsView> {
  return SettingsFacade.Get();
}

export function saveProvider(input: SaveProviderInput): Promise<SettingsView> {
  return SettingsFacade.SaveProvider(input);
}

export function deleteAPIKey(): Promise<void> {
  return SettingsFacade.DeleteAPIKey();
}
