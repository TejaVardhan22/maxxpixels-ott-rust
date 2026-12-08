import type { CatalogItem } from '../types';

export function getRentalOffer(item: CatalogItem) {
  const price = item.rentPrice;
  const hours = item.rentValidityHours ?? Number(item.rentDay) * 24;
  if (price === undefined || !Number.isFinite(price) || price <= 0 || !Number.isSafeInteger(hours) || hours <= 0) return null;
  const dayBased = hours > 24 && hours % 24 === 0;
  const value = dayBased ? hours / 24 : hours;
  const unit = dayBased ? 'day' : 'hour';
  const currency = (item.rentCurrency || 'INR').toUpperCase();
  if (!/^[A-Z]{3}$/.test(currency)) return null;
  const priceLabel = new Intl.NumberFormat('en-IN', { style: 'currency', currency }).format(price);
  return { price, hours, currency, priceLabel, durationLabel: `${value} ${unit}${value === 1 ? '' : 's'}` };
}
