import { APIProvider, Map, AdvancedMarker, InfoWindow } from '@vis.gl/react-google-maps';

const defaultCenter = {
  lat: 41.3114,
  lng: -105.5911,
};

function MapView({ results, selectedId, onSelect, selectedResult, userCoords }) {
  const initialCenter = selectedResult
    ? { lat: selectedResult.latitude, lng: selectedResult.longitude }
    : defaultCenter;

  const matchedItem =
    selectedResult?.matched_item ||
    selectedResult?.matchedItem ||
    'Item not available';

  return (
    <APIProvider apiKey={import.meta.env.VITE_GOOGLE_MAPS_API_KEY}>
      <Map
        defaultZoom={14}
        defaultCenter={initialCenter}
        mapId="go4food-map"
        gestureHandling="greedy"
        disableDefaultUI={false}
        className="google-map"
      >
        {userCoords?.lat && userCoords?.lon && (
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
            <div className={`map-marker ${selectedId === result.menu_item_id ? 'selected' : ''}`}>
              $
            </div>
          </AdvancedMarker>
        ))}

        {selectedResult && (
          <InfoWindow
            position={{ lat: selectedResult.latitude, lng: selectedResult.longitude }}
            onCloseClick={() => onSelect(null)}
            shouldFocus={false}
          >
            <div className="map-info-window">
              <h3 className="map-info-title">{selectedResult.name}</h3>
              <p className="map-info-item">{matchedItem}</p>
              <p className="map-info-address">{selectedResult.address}</p>

              {selectedResult.price && (
                <p className="map-info-price">Price: {selectedResult.price}</p>
              )}

              {selectedResult.distance_miles !== undefined && selectedResult.distance_miles !== null && (
                <p className="map-info-distance">
                  {selectedResult.distance_miles.toFixed(2)} miles away
                </p>
              )}

              {selectedResult.description && (
                <p className="map-info-description">{selectedResult.description}</p>
              )}

              {selectedResult.website_url && (
                <a
                  href={selectedResult.website_url}
                  target="_blank"
                  rel="noreferrer"
                  className="map-info-link"
                >
                  More Information
                </a>
              )}
            </div>
          </InfoWindow>
        )}
      </Map>
    </APIProvider>
  );
}

export default MapView;