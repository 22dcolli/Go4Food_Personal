import { APIProvider, Map, AdvancedMarker, InfoWindow } from '@vis.gl/react-google-maps';

const defaultCenter = {
  lat: 41.3114,
  lng: -105.5911,
};

function MapView({ results, selectedId, onSelect, selectedResult, userCoords }) {
  const initialCenter = selectedResult
    ? { lat: selectedResult.latitude, lng: selectedResult.longitude }
    : defaultCenter;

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
          <AdvancedMarker
            position={{ lat: userCoords.lat, lng: userCoords.lon }}
          >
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
              <strong>{selectedResult.name}</strong>
              <p>{selectedResult.matchedItem}</p>
              {selectedResult.price && <p>{selectedResult.price}</p>}
            </div>
          </InfoWindow>
        )}
      </Map>
    </APIProvider>
  );
}

export default MapView;