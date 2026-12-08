export class HttpError extends Error {
    status: number;
    errors: Record<string, string[]>;

    constructor(status: number, message: string, errors: Record<string, string[]> = {}) {
        super(message);
        this.status = status;
        this.errors = errors;
    }

    firstError(field?: string): string {
        if (field && this.errors[field]?.length) {
            return this.errors[field][0];
        }
        const first = Object.values(this.errors)[0];
        return first?.[0] ?? this.message;
    }
}

function csrfToken(): string {
    const meta = document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]');
    return meta?.content ?? '';
}

type Body = Record<string, unknown> | undefined;

export async function request<T>(method: string, url: string, body?: Body): Promise<T> {
    const headers: Record<string, string> = {
        Accept: 'application/json',
        'X-Requested-With': 'XMLHttpRequest',
    };

    const token = csrfToken();
    if (token) {
        headers['X-CSRF-TOKEN'] = token;
    }

    if (body !== undefined) {
        headers['Content-Type'] = 'application/json';
    }

    const res = await fetch(url, {
        method,
        headers,
        credentials: 'same-origin',
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    if (res.status === 204) {
        return undefined as T;
    }

    const text = await res.text();
    let payload: unknown = null;
    if (text) {
        try {
            payload = JSON.parse(text);
        } catch {
            payload = null;
        }
    }

    if (!res.ok) {
        const data = (payload ?? {}) as { message?: string; errors?: Record<string, string[]> };
        throw new HttpError(res.status, data.message ?? `Request failed (${res.status}).`, data.errors ?? {});
    }

    return payload as T;
}

export const http = {
    get: <T>(url: string) => request<T>('GET', url),
    post: <T>(url: string, body?: Body) => request<T>('POST', url, body),
    patch: <T>(url: string, body?: Body) => request<T>('PATCH', url, body),
    delete: <T>(url: string) => request<T>('DELETE', url),
};
