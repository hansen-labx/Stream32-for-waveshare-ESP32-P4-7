/*
 * SPDX-FileCopyrightText: 2024 Espressif Systems (Shanghai) CO LTD
 *
 * SPDX-License-Identifier: Apache-2.0
 */

#pragma once
#include "bsp/esp32_p4_wifi6_touch_lcd_7b.h"

#ifdef __cplusplus
extern "C" {
#endif

/* Stream32 BSP adapter additions (implemented in stream32_bsp_adapter.c). */
const char *bsp_display_status(void);
esp_err_t bsp_display_set_awake(bool awake);
esp_err_t bsp_display_set_brightness(uint32_t brightness_percent);
esp_err_t bsp_display_set_invert(bool invert);
bool bsp_display_invert(void);
esp_err_t bsp_display_set_rotation(uint16_t degrees);
uint16_t bsp_display_rotation(void);
esp_err_t bsp_display_set_flip(bool flip_x, bool flip_y);
void bsp_display_flip(bool *flip_x, bool *flip_y);
bool bsp_touch_read_raw(uint16_t *raw_x, uint16_t *raw_y);
esp_err_t bsp_touch_set_calibration(const float *coefficients);

#ifdef __cplusplus
}
#endif
