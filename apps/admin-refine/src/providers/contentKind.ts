export const isSeriesType = (value: unknown): boolean => {
  const key = String(value ?? "").toUpperCase().replace(/[\s_-]+/g, "");
  return ["SERIES", "WEBSERIES", "TVSERIES", "SHOW", "SHOWS", "TVSHOW", "TVSHOWS", "WEBSHOW", "WEBSHOWS"].includes(key);
};

export const isSeriesContent = (item: any): boolean =>
  item?.isSeries === true || item?.is_series === true ||
  [item?.contentType, item?.content_type, item?.type].some(isSeriesType);

export const canonicalContentType = (value: unknown): string =>
  isSeriesType(value) ? "SERIES" : String(value ?? "").trim().toUpperCase().replace(/[\s-]+/g, "_");
