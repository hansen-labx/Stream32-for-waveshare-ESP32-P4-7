/*
 * Stream32 adapter for the Waveshare ESP32-P4-WIFI6-Touch-LCD-7B BSP.
 *
 * The shared stream32_deck component talks to a small BSP contract
 * (bsp_display_lock/unlock, set_awake, set_brightness, set_invert,
 * rotation/flip, raw touch and calibration). Waveshare's BSP supplies the
 * low-level display/touch init and the LVGL port lock, but uses different
 * function names. This file bridges the two without touching either side.
 */
#include "bsp/esp-bsp.h"
#include "bsp/display.h"
#include "bsp/esp32_p4_wifi6_touch_lcd_7b.h"

#include "esp_check.h"
#include "esp_err.h"
#include "esp_lcd_panel_ops.h"
#include "esp_log.h"

static const char *TAG = "stream32_bsp";

/* panel handle exposed by the vendored BSP's panel driver */
extern esp_lcd_panel_handle_t bsp_display_get_panel(void);

/* The BSP keeps its GT911 panel mirrored (mirror_x/y) so touch coordinates
   already match the glass. No software rotation, flipping or inversion is
   offered by the 7B BSP, so those calls report ESP_ERR_NOT_SUPPORTED. */
static bool s_awake = true;
static uint32_t s_brightness = 100;
static bool s_invert;

const char *bsp_display_status(void)
{
    return s_awake ? "display-ready" : "display-asleep";
}

esp_err_t bsp_display_set_awake(bool awake)
{
    if (awake) {
        ESP_RETURN_ON_ERROR(bsp_display_backlight_on(), TAG, "backlight on");
        s_awake = true;
    } else {
        /* Keep the DSI stream and LVGL touch polling alive; the backlight is
           the dominant power draw, same policy as the Elecrow profile. */
        ESP_RETURN_ON_ERROR(bsp_display_backlight_off(), TAG, "backlight off");
        s_awake = false;
    }
    return ESP_OK;
}

esp_err_t bsp_display_set_brightness(uint32_t brightness_percent)
{
    if (brightness_percent > 100) {
        return ESP_ERR_INVALID_ARG;
    }
    s_brightness = brightness_percent;
    if (s_awake) {
        return bsp_display_brightness_set((int)brightness_percent);
    }
    return ESP_OK;
}

esp_err_t bsp_display_set_invert(bool invert)
{
    esp_lcd_panel_handle_t panel = bsp_display_get_panel();
    if (panel == NULL) {
        return ESP_ERR_INVALID_STATE;
    }
    esp_err_t err = esp_lcd_panel_invert_color(panel, invert);
    if (err == ESP_OK) {
        s_invert = invert;
    }
    return err;
}

bool bsp_display_invert(void)
{
    return s_invert;
}

/* Rotation is done by LVGL in software: the EK79007 runs in DSI video mode,
   where MADCTL mirroring does not change the scanned-out picture. LVGL also
   rotates touch input, so glass and picture stay aligned at every angle.
   The locked variant takes the LVGL port mutex, because lv_display_set_rotation
   must never run against a live LVGL task without it. */
extern esp_err_t bsp_display_set_rotation_locked(uint16_t degrees);
extern uint16_t bsp_display_current_rotation(void);

esp_err_t bsp_display_set_rotation(uint16_t degrees)
{
    return bsp_display_set_rotation_locked(degrees);
}

uint16_t bsp_display_rotation(void)
{
    return bsp_display_current_rotation();
}

esp_err_t bsp_display_set_flip(bool flip_x, bool flip_y)
{
    (void)flip_x;
    (void)flip_y;
    return ESP_ERR_NOT_SUPPORTED;
}

void bsp_display_flip(bool *flip_x, bool *flip_y)
{
    if (flip_x != NULL) {
        *flip_x = false;
    }
    if (flip_y != NULL) {
        *flip_y = false;
    }
}

/* GT911 is capacitive and reports screen coordinates directly, so raw
   sampling and calibration do not apply. */
bool bsp_touch_read_raw(uint16_t *raw_x, uint16_t *raw_y)
{
    (void)raw_x;
    (void)raw_y;
    return false;
}

esp_err_t bsp_touch_set_calibration(const float *coefficients)
{
    (void)coefficients;
    return ESP_ERR_NOT_SUPPORTED;
}
