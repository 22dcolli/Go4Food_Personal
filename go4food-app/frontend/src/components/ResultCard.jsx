function ResultCard({ result, isSelected, onClick }) {
  const matchedItem = result.matched_item || result.matchedItem || 'Item not available';

  return (
    <div
      className={`result-card ${isSelected ? 'selected' : ''}`}
      onClick={onClick}
    >
      <div className="result-card-header">
        <div>
          <h3 className="result-restaurant-name">{result.name}</h3>
          {/* Show the exact matched menu item clearly under the restaurant name */}
          <p className="result-item-name">{matchedItem}</p>
          <p className="result-address">{result.address}</p>
        </div>
      </div>

      <div className="result-main-row">
        <div className="result-icon-box">🍽️</div>

        <div className="result-content">
          <div className="result-price-item-row">
            <span className="result-price">{result.price || 'Price N/A'}</span>
          </div>

          {result.distance_miles !== undefined && result.distance_miles !== null && (
            <p className="result-distance">
              {result.distance_miles.toFixed(2)} miles away
            </p>
          )}

          {result.description && (
            <p className="result-description">{result.description}</p>
          )}

          {result.allergens?.length > 0 && (
            <p className="result-meta">
              <strong>Allergens:</strong> {result.allergens.join(', ')}
            </p>
          )}

          {result.dietary_tags?.length > 0 && (
            <p className="result-meta">
              <strong>Dietary:</strong> {result.dietary_tags.join(', ')}
            </p>
          )}

          {result.website_url && (
            <a
              href={result.website_url}
              target="_blank"
              rel="noreferrer"
              className="more-info-link"
              onClick={(e) => e.stopPropagation()}
            >
              More Information
            </a>
          )}
        </div>
      </div>
    </div>
  );
}

export default ResultCard;