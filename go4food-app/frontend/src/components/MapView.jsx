/*
REFERENCES

React
- React Hooks:
  https://react.dev/reference/react/hooks

Google Maps / vis.gl
- vis.gl React Google Maps:
  https://visgl.github.io/react-google-maps/
- APIProvider:
  https://visgl.github.io/react-google-maps/docs/api-reference/components/api-provider
- Map:
  https://visgl.github.io/react-google-maps/docs/api-reference/components/map
- AdvancedMarker:
  https://visgl.github.io/react-google-maps/docs/api-reference/components/advanced-marker
- Google Maps URLs / Directions Links:
  https://developers.google.com/maps/documentation/urls/get-started
*/



import { APIProvider, Map, AdvancedMarker } from '@vis.gl/react-google-maps';
import { useEffect, useMemo, useState } from 'react';
import { formatDisplayPrice } from '../utils/price';

const defaultCenter = {
  lat: 41.3114,
  lng: -105.5911,
};

const defaultZoom = 14;

function MapView({ results, selectedId, hoveredId, onSelect, selectedResult, userCoords }) {
  const initialCenter = useMemo(() => {
    // Pick the best starting center for the map
    if (selectedResult) {
      return {
        lat: selectedResult.latitude,
        lng: selectedResult.longitude,
      };
    }

    if (userCoords?.lat != null && userCoords?.lon != null) {
      return {
        lat: userCoords.lat,
        lng: userCoords.lon,
      };
    }

    if (results.length > 0) {
      return {
        lat: results[0].latitude,
        lng: results[0].longitude,
      };
    }

    return defaultCenter;
  }, [selectedResult, userCoords, results]);

  // Keep center and zoom in state so the user can move the map freely
  const [mapCenter, setMapCenter] = useState(initialCenter);
  const [mapZoom, setMapZoom] = useState(defaultZoom);

  useEffect(() => {
    // When a result is selected, jump the map to that result
    if (selectedResult) {
      setMapCenter({
        lat: selectedResult.latitude,
        lng: selectedResult.longitude,
      });
      return;
    }

    // If there are no results but we do know the user's location,
    // center the map there instead
    if (userCoords?.lat != null && userCoords?.lon != null && results.length === 0) {
      setMapCenter({
        lat: userCoords.lat,
        lng: userCoords.lon,
      });
    }
  }, [selectedResult, userCoords, results.length]);

  const matchedItem =
    selectedResult?.matched_item ||
    selectedResult?.matchedItem ||
    'Item not available';

  const hasDistance =
    selectedResult?.distance_miles != null && selectedResult.distance_miles >= 0;

  // Support either backend naming style just in case
  const dietaryTags =
    selectedResult?.dietary_tags ||
    selectedResult?.dietaryTags ||
    [];

  const allergens = selectedResult?.allergens || [];
  const displayPrice = formatDisplayPrice(selectedResult?.price);

  const recenterTarget = selectedResult
    ? { lat: selectedResult.latitude, lng: selectedResult.longitude }
    : userCoords?.lat != null && userCoords?.lon != null
      ? { lat: userCoords.lat, lng: userCoords.lon }
      : results.length > 0
        ? { lat: results[0].latitude, lng: results[0].longitude }
        : defaultCenter;

  return (
    <div className="map-shell">
      <APIProvider apiKey={import.meta.env.VITE_GOOGLE_MAPS_API_KEY}>
        <Map
          center={mapCenter}
          zoom={mapZoom}
          onCameraChanged={(ev) => {
            // Save the user's current map position and zoom level
            setMapCenter(ev.detail.center);
            setMapZoom(ev.detail.zoom);
          }}
          mapId="go4food-map"
          gestureHandling="greedy"
          disableDefaultUI={false}
          className="google-map"
        >
          {userCoords?.lat != null && userCoords?.lon != null && (
            <AdvancedMarker position={{ lat: userCoords.lat, lng: userCoords.lon }}>
              <div className="user-marker">You</div>
            </AdvancedMarker>
          )}

          {results.map((result) => (
            <AdvancedMarker
              key={result.menu_item_id}
              position={{ lat: result.latitude, lng: result.longitude }}
              onClick={() => onSelect(result.menu_item_id)}
            >
              <div
                className={`map-marker ${
                  selectedId === result.menu_item_id ? 'selected' : ''
                } ${hoveredId === result.menu_item_id ? 'hovered' : ''}`}
              >
                $
              </div>
            </AdvancedMarker>
          ))}

          {selectedResult && (
            <AdvancedMarker
              position={{ lat: selectedResult.latitude, lng: selectedResult.longitude }}
              zIndex={1000}
            >
              <div className="map-popup-wrapper">
                <div
                  className="map-popup-card"
                  onClick={(e) => e.stopPropagation()}
                >
                  <button
                    className="map-popup-close"
                    onClick={(e) => {
                      // Stop this click from triggering the marker again
                      e.stopPropagation();
                      onSelect(null);
                    }}
                    aria-label="Close popup"
                  >
                    ✕
                  </button>

                  <h3 className="map-popup-title">{matchedItem}</h3>
                  <p className="map-popup-restaurant">{selectedResult.name}</p>
                  <p className="map-popup-address">{selectedResult.address}</p>

                  <div className="map-popup-chip-row">
                    {displayPrice && (
                      <span className="map-popup-chip strong">{displayPrice}</span>
                    )}

                    {hasDistance && (
                      <span className="map-popup-chip">
                        {selectedResult.distance_miles.toFixed(2)} mi away
                      </span>
                    )}
                  </div>

                  {dietaryTags.length > 0 && (
                    <div className="map-popup-chip-row">
                      {dietaryTags.map((tag) => (
                        <span key={tag} className="map-popup-chip subtle">
                          {tag}
                        </span>
                      ))}
                    </div>
                  )}

                  {allergens.length > 0 && (
                    <div className="map-popup-chip-row">
                      {allergens.map((allergen) => (
                        <span key={allergen} className="map-popup-chip allergen">
                          {allergen}
                        </span>
                      ))}
                    </div>
                  )}

                  <div className="map-popup-link-row">
                    {selectedResult.website_url && (
                      <a
                        href={selectedResult.website_url}
                        target="_blank"
                        rel="noreferrer"
                        className="map-popup-link"
                        onClick={(e) => e.stopPropagation()}
                      >
                        Website
                      </a>
                    )}

                    <a
                      href={`https://www.google.com/maps/dir/?api=1&destination=${selectedResult.latitude},${selectedResult.longitude}`}
                      target="_blank"
                      rel="noreferrer"
                      className="map-popup-link secondary"
                      onClick={(e) => e.stopPropagation()}
                    >
                      Directions
                    </a>
                  </div>
                </div>

                <div className="map-popup-arrow" />
              </div>
            </AdvancedMarker>
          )}
        </Map>
      </APIProvider>

      <div className="map-overlay-actions">
        <button
          className="map-recenter-button"
          onClick={() => setMapCenter(recenterTarget)}
        >
          Recenter
        </button>
      </div>
    </div>
  );
}

export default MapView;
