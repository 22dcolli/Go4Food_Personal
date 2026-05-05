/*
REFERENCES

React
- React Components:
  https://react.dev/learn/your-first-component
- Responding to Events:
  https://react.dev/learn/responding-to-events

Accessibility / HTML
- MDN KeyboardEvent key:
  https://developer.mozilla.org/en-US/docs/Web/API/KeyboardEvent/key
- MDN ARIA pressed state:
  https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-pressed
- MDN button role:
  https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Roles/button_role
- MDN rel="noreferrer":
  https://developer.mozilla.org/en-US/docs/Web/HTML/Attributes/rel/noreferrer
*/


import { formatDisplayPrice } from '../utils/price';

function ResultCard({
  result,
  isSelected,
  isHovered,
  onClick,
  onHoverStart,
  onHoverEnd,
  cardRef,
}) {
  const matchedItem = result.matched_item || result.matchedItem || 'Item not available';

  const hasDistance =
    result.distance_miles !== undefined &&
    result.distance_miles !== null &&
    result.distance_miles >= 0;

  // Support both naming styles just in case
  const dietaryTags = result.dietary_tags || result.dietaryTags || [];
  const allergens = result.allergens || [];
  const displayPrice = formatDisplayPrice(result.price);

  return (
    <div
      ref={cardRef}
      className={`result-card ${isSelected ? 'selected' : ''} ${isHovered ? 'hovered' : ''}`}
      onClick={onClick}
      onMouseEnter={onHoverStart}
      onMouseLeave={onHoverEnd}
      onFocus={onHoverStart}
      onBlur={onHoverEnd}
      onKeyDown={(e) => {
        // Let keyboard users activate the card too
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          onClick();
        }
      }}
      role="button"
      tabIndex={0}
      aria-pressed={isSelected}
    >
      <div className="result-card-selection-rail" />

      <div className="result-card-header">
        <div className="result-title-block">
          <h3 className="result-item-name">{matchedItem}</h3>
          <p className="result-restaurant-name">{result.name}</p>
          <p className="result-address">{result.address}</p>
        </div>

        {isSelected && (
          <span className="result-card-badge">Selected</span>
        )}
      </div>

      <div className="result-meta-pill-row">
        <span className="meta-pill strong">{displayPrice || 'Price N/A'}</span>

        {hasDistance && (
          <span className="meta-pill">{result.distance_miles.toFixed(2)} mi away</span>
        )}
      </div>

      {result.description && (
        <p className="result-description">{result.description}</p>
      )}

      {dietaryTags.length > 0 && (
        <div className="tag-row">
          {dietaryTags.map((tag) => (
            <span key={tag} className="tag-chip dietary">
              {tag}
            </span>
          ))}
        </div>
      )}

      {allergens.length > 0 && (
        <div className="tag-row">
          {allergens.map((allergen) => (
            <span key={allergen} className="tag-chip allergen">
              {allergen}
            </span>
          ))}
        </div>
      )}

      {result.website_url && (
        <div className="card-action-row">
          <a
            href={result.website_url}
            target="_blank"
            rel="noreferrer"
            className="more-info-link"
            onClick={(e) => e.stopPropagation()}
          >
            Website
          </a>
        </div>
      )}
    </div>
  );
}

export default ResultCard;
