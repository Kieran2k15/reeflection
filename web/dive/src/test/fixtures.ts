import { type Dive, type Trip } from '../api'

// Test data: a trip or dive with sensible defaults, and only the fields a test cares about set

export function makeTrip(fields: Partial<Trip> & { id: string, name: string }): Trip {
  return { cover_id: null, first_dive: null, last_dive: null, dive_count: 0, photo_count: 0, ...fields }
}

export function makeDive(fields: Partial<Dive> & { id: string }): Dive {
  return {
    dive_date: '2026-05-09',
    dive_time: '08:00:00',
    start_time_utc: null,
    utc_offset_s: null,
    duration_seconds: 2700,
    surface_interval_s: null,
    max_depth_m: 20,
    min_temp_c: 28,
    format: 'fit',
    filename: 'dive.fit',
    water_type: null,
    water_density: null,
    start_latitude: null,
    start_longitude: null,
    end_latitude: null,
    end_longitude: null,
    site_name: null,
    location: null,
    dive_notes: null,
    exclude_from_stats: false,
    trip_id: null,
    position: null,
    computer: null,
    boat: null,
    dive_center: null,
    entry: null,
    weather: null,
    body_of_water: null,
    air_temp_c: null,
    surface_temp_c: null,
    visibility: null,
    visibility_m: null,
    waves: null,
    current: null,
    surge: null,
    suit: null,
    hood: null,
    gloves: null,
    boots: null,
    vest: null,
    weight_kg: null,
    weighting: null,
    cylinder_material: null,
    cylinder_size: null,
    cylinder_size_unit: null,
    gas: null,
    oxygen_percent: null,
    helium_percent: null,
    start_pressure_bar: null,
    end_pressure_bar: null,
    dive_types: [],
    ...fields,
  }
}
