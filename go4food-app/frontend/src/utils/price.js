export function formatDisplayPrice(price) {
  if (price == null) return '';

  const trimmedPrice = String(price).trim();
  if (!trimmedPrice) return '';

  return trimmedPrice.startsWith('$') ? trimmedPrice : `$${trimmedPrice}`;
}
