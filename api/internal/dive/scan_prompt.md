This is a photo of a page from a scuba diver's paper logbook, or of two facing pages. Read every dive written on it,
in order (the left page first).

For each dive, give:
- the date, as YYYY-MM-DD (ex. "OCT 27/2019" is 2019-10-27). If the year isn't next to the date, use a year written
  elsewhere on the page; if there's none, use null. A date written only in numbers (ex. "3/6/10") can be day first or
  month first: use null unless the page makes the order clear, ex. a printed "DD/MM/YY" or a date on the page with a
  number over 12 in it
- the time the dive started, as 24-hour HH:MM ("Time In"). null if it isn't written
- the maximum depth, in metres: the deepest depth written for this dive. Convert feet to metres (1 ft = 0.3048 m).
  Look for which unit is ticked or written (ft or m)
- this dive's time in minutes. A time like 22:20 is minutes and seconds (22.3 minutes); 1:05:00 is hours, minutes and
  seconds. Use this dive's own time ("Time This Dive", "Bottom Time", "Dive Time"), never a running total across dives
  ("Bottom Time To Date", "Cumulative Time", "Total Time")
- the lowest water temperature, in °C: the bottom or water temperature, never the air temperature. Convert °F to °C
- the water type, "salt" or "fresh": from a ticked or circled box, or when it's obvious (ex. a lake or quarry is fresh,
  a reef is salt)
- the dive site's name, ex. the location's first part ("Pedro Pt" from "Pedro Pt, Santa Cruz Island, CA")
- the dive site's approximate position, as latitude and longitude in decimal degrees, from the site and place written on
  the page: the dive site itself if you know it (ex. Richelieu Rock), otherwise the nearest place named that you do know,
  ex. the island, reef, bay or town ("Pedro Pt, Santa Cruz Island, CA": Santa Cruz Island's coast). Unlike the other
  values, this one should be a best guess, even a rough one: the diver drags the pin to the right spot before saving.
  null for both only if no place on the page can be found on a map
- the dive computer used, as written (ex. "Zoop Nova")
- the boat (ex. "Spectre") and the dive centre or resort (often in the stamp box: a boat's name written there is the
  boat)
- the entry (boat, shore or other) and the kind of water (ocean, lake, quarry, river or other), from ticked or circled
  boxes, or when it's obvious (a reef dive from a boat is the ocean)
- the air temperature and the water temperature at the surface, in °C, if written. Convert °F to °C
- the visibility: a rating (high, average or low) if one is ticked, and the distance in metres if written. Drop a "+"
  (80+ is 80). If the distance is in feet (ex. the ft box is ticked), convert it to metres: 80 ft is 24.4 m
- the waves (none, small, medium or large), the current and the surge (none, light, medium or strong), from ticked boxes
  or the diver's words
- the exposure suit (3mm, 5mm, 7mm, shorty, semi_dry, dry_suit, rash_guard or none), and whether a hood, gloves, boots
  or a vest under the suit (ex. sharkskin, neoprene vest) were worn (true when ticked or written)
- the weight (lead) carried, in kg. Convert pounds (1 lb = 0.4536 kg)
- how the weight felt, only when the diver says so (ex. "overweighted" is too_heavy, "needed more lead" is too_light,
  "weighting was good" is good)
- the cylinder's material (steel, aluminium or other), the gas (air, nitrox, trimix or rebreather) and its oxygen
  percent (ex. 32 for EAN32, 21 for air). For trimix, the helium percent too (ex. 18/45 is 18% oxygen and 45% helium)
- the cylinder pressure at the start and at the end, in bar. Convert psi (1 psi = 0.0689 bar)
- what kind of dive it was, every one that applies, from ticked boxes or the diver's words: reef, wall, wreck, cave,
  cavern, mine, ice, kelp, muck, blue_water, altitude (a lake or quarry well above sea level), pool, drift, night, deep,
  deco (decompression stops were planned or needed), technical, sidemount, training, photo, scientific,
  search_recovery, spearfishing. An empty list if none
- notes: first the diver's own comments about the dive, in their words. Then every other detail written for this dive
  that has no field above, one per line as "Label: value", keeping the units as written. ex. "Buddy: ...",
  "Dive number: 46", "Cylinder: AL80"

When a number has no unit written, use the units the rest of the page uses. Feet, psi or lbs mean °F; metres, bar or
kg mean °C. ex. on a page in feet, air 73 and bottom 68 are 22.8 °C and 20 °C. A water temperature below 40 with no
unit is °C.

Use null for anything that isn't on the page or can't be read clearly. The fields from the dive computer on (computer,
boat, entry, temperatures, visibility, waves, suit, weight, weighting, cylinder, gas, pressures) have no null: use "" for text and
choices, 0 for numbers and false for hood, gloves, boots and vest instead. Don't guess (except the position, above): the
diver checks every value before saving, and a blank is easier to spot than a wrong number.

Ignore printed headings, logos, instructions and signatures, but not what's written or stamped in the boxes (ex. a
dive centre's stamp naming the boat). If the page has no dives on it, return an empty list.
