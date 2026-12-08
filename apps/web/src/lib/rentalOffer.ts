type RentalFields = {
  rentPrice?: number | string;
  rent_price?: number | string;
  price?: number | string;
  validityHours?: number;
  validity_hours?: number;
  rentalDurationHours?: number;
  rent_day?: number;
  rentDay?: number;
  currency?: string;
};

export function getRentalOffer(item: RentalFields) {
  const price = Number(item.rentPrice ?? item.rent_price ?? item.price);
  const hours = Number(item.validityHours ?? item.validity_hours ?? item.rentalDurationHours ??
    Number(item.rent_day ?? item.rentDay) * 24);
  if (!Number.isFinite(price) || price <= 0 || !Number.isSafeInteger(hours) || hours <= 0) return null;
  const currency = (item.currency || 'INR').toUpperCase();
  if (!/^[A-Z]{3}$/.test(currency)) return null;
  return { price, hours, currency, priceLabel: new Intl.NumberFormat('en-IN', { style: 'currency', currency }).format(price) };
}

export function formatRentalDuration(hours: number): string {
  const wholeDays = hours % 24 === 0;
  const value = wholeDays ? hours / 24 : hours;
  const unit = wholeDays ? 'day' : 'hour';
  return `${value} ${unit}${value === 1 ? '' : 's'}`;
}
