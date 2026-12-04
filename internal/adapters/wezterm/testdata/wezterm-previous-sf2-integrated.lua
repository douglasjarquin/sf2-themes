-- Pull in the wezterm API
local wezterm = require("wezterm")

-- This will hold the configuration.
local config = wezterm.config_builder()

-- Catppuccin is built into WezTerm (https://github.com/catppuccin/wezterm).
-- Mocha/Latte track macOS light/dark; nvim and herdr use the same pairing.
local function scheme_for_appearance(appearance)
  if appearance:find("Dark") then
    return "Catppuccin Mocha"
  else
    return "Catppuccin Latte"
  end
end

local sf2_current = "/home/fighter/.config/sf2-theme/wezterm-current.lua"
local sf2_scheme = nil
local sf2_light = false
local sf2_pcall = pcall
if sf2_pcall then
  sf2_pcall(function()
    local sf2_wezterm = require("wezterm")
    if sf2_wezterm and sf2_wezterm.add_to_config_reload_watch_list then
      sf2_wezterm.add_to_config_reload_watch_list(sf2_current)
    end
  end)
  sf2_pcall(function()
    local sf2_chunk = loadfile and loadfile(sf2_current)
    if sf2_chunk then
      sf2_scheme, sf2_light = sf2_chunk()
    end
    if sf2_scheme then
      config.color_scheme = sf2_scheme
      local sf2_env = config.set_environment_variables or {}
      sf2_env.TERM_THEME = (sf2_light == true) and "light" or "dark"
      config.set_environment_variables = sf2_env
    end
  end)
end

config.font = wezterm.font("Monaspace Neon")
config.font_size = 16

config.enable_tab_bar = false

config.window_decorations = "RESIZE"

config.window_background_opacity = 1.0
config.macos_window_background_blur = 10

config.window_close_confirmation = "NeverPrompt"

-- and finally, return the configuration to wezterm
return config
