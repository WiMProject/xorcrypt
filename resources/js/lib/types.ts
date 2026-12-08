export type Role = 'user' | 'reseller' | 'admin';

export type User = {
    id: number;
    name: string;
    email: string;
    role: Role;
    phone: string;
    headline: string;
    default_profile: string;
    default_layers: number;
    default_watermark: string;
    default_bind: string;
    reduce_motion: boolean;
    created_at: string;
};

export type Plan = {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    price_cents: number;
    currency: string;
    duration_days: number;
    max_bytes: number;
    profile: string;
    is_trial: boolean;
};

export type Subscription = {
    id: number;
    plan_id: number;
    status: string;
    source: string;
    starts_at: string;
    ends_at: string | null;
    plan?: Plan;
};

export type Access = {
    plan: Plan | null;
    subscription: Subscription | null;
    expires_at: string | null;
    profile: string;
    max_bytes: number;
    max_layers: number;
    unlimited: boolean;
};

export type Job = {
    id: number;
    name: string;
    profile: string;
    status: string;
    error: string | null;
    bytes_in: number;
    bytes_out: number;
    stats: string | null;
    created_at: string;
};

export type JobDetail = Job & { output: string | null };

export type APIKey = {
    id: number;
    name: string;
    prefix: string;
    last_used_at: string | null;
    expires_at: string | null;
    revoked_at: string | null;
    created_at: string;
};

export type LicenseKey = {
    id: number;
    plan_id: number;
    key: string;
    duration_days: number;
    status: 'unused' | 'redeemed' | 'revoked';
    redeemed_by: number | null;
    redeemed_at: string | null;
    expires_at: string | null;
    created_at: string;
};

export type LedgerRow = {
    id: number;
    amount: number;
    balance_after: number;
    reason: string;
    reference: string | null;
    created_at: string;
};

export type SeriesPoint = {
    day: string;
    count: number;
};

export type SharedProps = {
    name: string;
    auth: User | null;
    status: string | null;
    [key: string]: unknown;
};

export type EncodeResult = {
    id: number;
    name: string;
    profile: string;
    bytes_in: number;
    bytes_out: number;
    output: string;
    stats: {
        bytes_in: number;
        bytes_out: number;
        strings: number;
        numbers: number;
        flattened: number;
        dead: number;
        layers: number;
    };
};
