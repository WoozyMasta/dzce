// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

// WeatherSection configures one weather channel, such as rain, fog, or wind.
// It defines the initial target, the channel's allowed range,
// and the timing and size of later transitions.
type WeatherSection struct {
	// Current sets the initial target value, the time to reach it,
	// and how long to hold it before the channel changes again.
	Current *WeatherCurrent `json:"current,omitempty" xml:"current,omitempty"`

	// Limits sets the absolute minimum and maximum values allowed for this channel.
	Limits *WeatherMinMax `json:"limits,omitempty" xml:"limits,omitempty"`

	// TimeLimits bounds the duration of weather transitions in seconds.
	TimeLimits *WeatherMinMax `json:"timelimits,omitempty" xml:"timelimits,omitempty"`

	// ChangeLimits sets the minimum and maximum size of a change between successive channel targets.
	ChangeLimits *WeatherMinMax `json:"changelimits,omitempty" xml:"changelimits,omitempty"`

	// Thresholds gates a dependent channel on the value of its controlling channel.
	// For rain and snowfall, the controlling channel is overcast.
	Thresholds *WeatherThresholds `json:"thresholds,omitempty" xml:"thresholds,omitempty"`
}

// WeatherCurrent sets the initial target and transition schedule for one weather channel.
type WeatherCurrent struct {
	// Actual is the initial target value for the channel, within its Limits.
	Actual string `json:"actual,omitempty" xml:"actual,attr,omitempty" jsonschema:"example=0.45"`

	// Time is how long the channel takes to reach Actual, in seconds.
	Time string `json:"time,omitempty" xml:"time,attr,omitempty" jsonschema:"example=120"`

	// Duration is how long the channel holds Actual after reaching it, in seconds.
	Duration string `json:"duration,omitempty" xml:"duration,attr,omitempty" jsonschema:"example=240"`
}

// WeatherMinMax stores lower and upper numeric bounds for a weather setting.
type WeatherMinMax struct {
	// Min sets the lower bound for the channel value, transition time or change, according to the parent element.
	Min string `json:"min,omitempty" xml:"min,attr,omitempty" jsonschema:"example=0.0"`

	// Max sets the upper bound for the channel value, transition time or change, according to the parent element.
	Max string `json:"max,omitempty" xml:"max,attr,omitempty" jsonschema:"example=1.0"`
}

// WeatherThresholds controls when a dependent channel may be active based on the value of its controlling channel,
// and how quickly it stops when the value leaves the allowed range.
type WeatherThresholds struct {
	// Min is the minimum controlling-channel value that permits this channel.
	Min string `json:"min,omitempty" xml:"min,attr,omitempty" jsonschema:"example=0.6"`

	// Max is the maximum controlling-channel value that permits this channel.
	Max string `json:"max,omitempty" xml:"max,attr,omitempty" jsonschema:"example=1.0"`

	// End is how long, in seconds, the dependent channel takes
	// to stop after the controlling value leaves the allowed range.
	End string `json:"end,omitempty" xml:"end,attr,omitempty" jsonschema:"example=60"`
}

// WeatherStorm configures lightning generation during storms.
type WeatherStorm struct {
	// Density controls lightning strike density on a scale from 0 to 1.
	Density string `json:"density,omitempty" xml:"density,attr,omitempty" jsonschema:"example=1.0"`

	// Threshold is the overcast value, from 0 to 1, above which lightning may appear.
	Threshold string `json:"threshold,omitempty" xml:"threshold,attr,omitempty" jsonschema:"example=0.9"`

	// Timeout is the delay between lightning strikes, in seconds.
	Timeout string `json:"timeout,omitempty" xml:"timeout,attr,omitempty" jsonschema:"example=45"`
}
