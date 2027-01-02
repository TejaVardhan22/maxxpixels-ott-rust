import { AppConfig } from '../core/config';

export interface ApiRequestOptions {
  userToken?: string;
  queryParams?: Record<string, any>;
  timeoutMs?: number;
  headers?: Record<string, string>;
  isFormUrlEncoded?: boolean;
  anonymous?: boolean;
  reportNetworkErrors?: boolean;
}

const DEFAULT_TIMEOUT_MS = 25000;
const PROFILE_READS = new Set(['payments/my-subscription', 'auth/profile', 'profiles']);
const AUTHENTICATED_AUTH_PATHS = new Set(['auth/profile', 'auth/me', 'auth/email-change', 'auth/tv/activate']);
export type SessionRefreshResult = 'refreshed' | 'rejected' | 'unavailable';

export class ApiClient {
  private static inFlightReads = new Map<string, Promise<any>>();
  private static userTokenGetter?: () => string | undefined;
  private static sessionVersionGetter?: () => number;
  private static sessionRefresher?: () => Promise<SessionRefreshResult>;
  private static unauthorizedHandler?: () => void | Promise<void>;
  private static errorReporter?: (error: any, context: { action?: string; extra?: Record<string, any> }) => void;

  public static setErrorReporter(
    reporter: (error: any, context: { action?: string; extra?: Record<string, any> }) => void
  ) {
    this.errorReporter = reporter;
  }

  public static setSessionRefresher(refresher: () => Promise<SessionRefreshResult>) {
    this.sessionRefresher = refresher;
  }

  public static setAuthTokenGetter(getter: () => string | undefined, sessionVersionGetter?: () => number) {
    this.userTokenGetter = getter;
    this.sessionVersionGetter = sessionVersionGetter;
  }

  public static setUnauthorizedHandler(handler: () => void | Promise<void>) {
    this.unauthorizedHandler = handler;
  }

  public static getUserToken(): string | undefined {
    return this.userTokenGetter ? this.userTokenGetter() : undefined;
  }

  private static encodeFormBody(body: Record<string, any>): string {
    return Object.entries(body)
      .map(([key, value]) => {
        const encodedKey = encodeURIComponent(key);
        const encodedVal = encodeURIComponent(value !== undefined && value !== null ? String(value) : '');
        return `${encodedKey}=${encodedVal}`;
      })
      .join('&');
  }

  private static buildUrl(path: string, queryParams?: Record<string, any>): string {
    const cleanPath = path.replace(/^\/+/, '');
    let url = `${AppConfig.apiBaseUrl}/${cleanPath}`;

    if (queryParams && Object.keys(queryParams).length > 0) {
      const queryStr = Object.entries(queryParams)
        .filter(([_, v]) => v !== undefined && v !== null)
        .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
        .join('&');
      if (queryStr.length > 0) {
        url = `${url}?${queryStr}`;
      }
    }
    return url;
  }

  private static buildHeaders(options?: ApiRequestOptions, isJson: boolean = true): Record<string, string> {
    const headers: Record<string, string> = {
      'Accept': 'application/json',
      'Content-Type': isJson ? 'application/json' : 'application/x-www-form-urlencoded',
      ...(options?.headers || {}),
    };

    const tokenToUse = options?.anonymous ? undefined : options?.userToken || this.getUserToken();
    if (tokenToUse) {
      headers['Authorization'] = tokenToUse.startsWith('Bearer ') ? tokenToUse : `Bearer ${tokenToUse}`;
    }

    return headers;
  }

  private static async executeRequest(
    method: string,
    path: string,
    body?: any,
    options?: ApiRequestOptions,
    retried = false,
    requestHeaders?: Record<string, string>
  ): Promise<any> {
    const url = this.buildUrl(path, options?.queryParams);
    const isForm = options?.isFormUrlEncoded === true;
    const headers = requestHeaders ?? this.buildHeaders(options, !isForm);
    const sessionToken = this.getUserToken();
    const sessionVersion = this.sessionVersionGetter?.();
    const usesCurrentSession = !options?.anonymous && sessionToken && headers.Authorization === `Bearer ${sessionToken.replace(/^Bearer /, '')}`;
    const isCurrentSession = () => this.getUserToken() && this.sessionVersionGetter?.() === sessionVersion;

    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    if (isFormData) {
      delete headers['Content-Type'];
    }

    const controller = new AbortController();
    const timeoutMs = options?.timeoutMs || DEFAULT_TIMEOUT_MS;
    const startedAt = Date.now();
    let phase = 'headers';
    const timeoutId = setTimeout(() => controller.abort(), timeoutMs);

    const requestInit: RequestInit = {
      method,
      headers,
      signal: controller.signal,
    };

    if (body !== undefined && body !== null && method !== 'GET' && method !== 'HEAD') {
      if (isFormData) {
        requestInit.body = body;
      } else if (isForm && typeof body === 'object') {
        requestInit.body = this.encodeFormBody(body);
      } else if (typeof body === 'string') {
        requestInit.body = body;
      } else {
        requestInit.body = JSON.stringify(body);
      }
    }

    try {
      const response = await fetch(url, requestInit);
      phase = 'body';
      const responseText = await response.text();
      clearTimeout(timeoutId);
      let payload: any = null;
      if (responseText && responseText.trim().length > 0) {
        try {
          payload = JSON.parse(responseText);
        } catch {
          payload = responseText;
        }
      }

      const requestPath = path.replace(/^\/+/, '').split('?')[0];
      const canRefresh = !requestPath.startsWith('auth/') || AUTHENTICATED_AUTH_PATHS.has(requestPath);
      if (response.status === 401 && canRefresh && usesCurrentSession && isCurrentSession()) {
        let result: SessionRefreshResult = 'unavailable';
        if (this.getUserToken() !== sessionToken) {
          result = 'refreshed';
        } else if (payload?.code === 'SESSION_REVOKED') {
          result = 'rejected';
        } else if (!retried && this.sessionRefresher) {
          try {
            result = await this.sessionRefresher();
          } catch {}
        }
        if (result === 'refreshed' && !retried && isCurrentSession()) {
          return this.executeRequest(method, path, body, { ...options, userToken: this.getUserToken() }, true);
        }
        if (result === 'rejected' && isCurrentSession() && this.getUserToken() === sessionToken) {
          try {
            await this.unauthorizedHandler?.();
          } catch {}
          throw Object.assign(new Error('Session expired. Please sign in again.'), {
            status: 401, payload, isSessionExpired: true,
          });
        }
        if (isCurrentSession()) {
          throw Object.assign(new Error('Unable to verify your session right now. Please try again.'), {
            status: 503, payload,
          });
        }
      }

      if (!response.ok || payload?.success === false || (typeof payload?.status === 'number' && payload.status >= 400)) {
        let errorMsg = `API request failed with HTTP ${response.status}`;
        if (payload && typeof payload === 'object') {
          errorMsg = payload.message || payload.error || payload.errors || errorMsg;
        } else if (typeof payload === 'string' && payload.trim().length > 0) {
          errorMsg = payload.trim();
        }
        const rawErrorMsg =
          typeof errorMsg === 'string' && errorMsg.trim() ? errorMsg.trim() : `HTTP ${response.status}`;
        if (typeof errorMsg === 'string') {
          const lower = errorMsg.toLowerCase();
          const techLeaks = [
            'ambiguous',
            'handler',
            'internal error',
            'internal server error',
            'exception',
            'sqlstate',
            'sql:',
            'sql ',
            'pq:',
            'gorm',
            'postgres',
            'redis',
            'panic',
            'dial tcp',
            'connection refused',
            'econnrefused',
            'bunny',
            'razorpay',
            'firebase',
            'nginx',
            'cloudflare',
            'bad gateway',
            'golang',
            'json:',
            'unmarshal',
            'strconv',
            'syntax error',
            '<!doctype',
            '<html',
          ];
          const refId =
            payload && typeof payload === 'object' && typeof payload.referenceId === 'string'
              ? payload.referenceId
              : '';
          const refSuffix = refId ? ` (Ref: ${refId})` : '';
          if (response.status >= 500) {
            errorMsg = `Unable to complete your request at this time. Please try again shortly.${refSuffix}`;
          } else if (techLeaks.some((k) => lower.includes(k))) {
            errorMsg = `Unable to complete your request at this time. Please try again shortly.${refSuffix}`;
          }
        } else if (response.status >= 500) {
          errorMsg = 'Unable to complete your request at this time. Please try again shortly.';
        }
        const err: any = new Error(typeof errorMsg === 'string' ? errorMsg : 'Unable to complete your request at this time.');
        err.status = response.status;
        err.payload = payload;
        if (response.status >= 500) {
          this.errorReporter?.(new Error(rawErrorMsg), {
            action: 'API_HTTP_5XX',
            extra: { method, path, status: response.status },
          });
        }
        throw err;
      }

      if (payload && typeof payload === 'object') {
        if (payload.data !== undefined) {
          if (payload.data && typeof payload.data === 'object' && !Array.isArray(payload.data)) {
            if (Array.isArray((payload.data as any).content)) {
              return (payload.data as any).content;
            }
            if (Array.isArray((payload.data as any).result)) {
              return (payload.data as any).result;
            }
          }
          return payload.data;
        }
        if (payload.result !== undefined) {
          if (payload.result && typeof payload.result === 'object' && !Array.isArray(payload.result)) {
            if (Array.isArray((payload.result as any).content)) {
              return (payload.result as any).content;
            }
          }
          return payload.result;
        }
      }

      return payload;
    } catch (e: any) {
      const extra = { method, path: path.split('?')[0], timeoutMs, elapsedMs: Date.now() - startedAt, phase };
      if (controller.signal.aborted || e?.name === 'AbortError') {
        const timeoutErr = new Error('Request timed out. Please verify server connection.');
        if (options?.reportNetworkErrors !== false) {
          this.errorReporter?.(timeoutErr, { action: 'API_TIMEOUT', extra });
        }
        throw timeoutErr;
      }
      if (!e?.status) {
        if (options?.reportNetworkErrors !== false) {
          this.errorReporter?.(e, { action: 'API_NETWORK_ERROR', extra });
        }
        throw new Error('Unable to connect right now. Please check your internet connection and try again.');
      }
      throw e;
    } finally {
      clearTimeout(timeoutId);
    }
  }

  public static getApi(path: string, options?: ApiRequestOptions): Promise<any> {
    if (!PROFILE_READS.has(path.replace(/^\/+/, ''))) {
      return this.executeRequest('GET', path, undefined, options);
    }
    const headers = this.buildHeaders(options, !options?.isFormUrlEncoded);
    const key = JSON.stringify([
      this.buildUrl(path, options?.queryParams),
      Object.entries(headers).sort(),
      options?.timeoutMs || DEFAULT_TIMEOUT_MS,
      Boolean(options?.anonymous),
      options?.reportNetworkErrors !== false,
    ]);
    const existing = this.inFlightReads.get(key);
    if (existing) return existing;
    const request = this.executeRequest('GET', path, undefined, options, false, headers)
      .finally(() => this.inFlightReads.delete(key));
    this.inFlightReads.set(key, request);
    return request;
  }

  public static async postApi(path: string, body?: any, options?: ApiRequestOptions): Promise<any> {
    return this.executeRequest('POST', path, body, options);
  }

  public static async putApi(path: string, body?: any, options?: ApiRequestOptions): Promise<any> {
    return this.executeRequest('PUT', path, body, options);
  }

  public static async deleteApi(path: string, options?: ApiRequestOptions): Promise<any> {
    return this.executeRequest('DELETE', path, undefined, options);
  }

  public static async patchApi(path: string, body?: any, options?: ApiRequestOptions): Promise<any> {
    return this.executeRequest('PATCH', path, body, options);
  }
}
