export type User = {
  id: string;
  email: string;
  role: "admin" | "user";
};

export type Session = {
  id: string;
  elevated_until: string | null;
  expires_at: string;
};

export type ChallengeResponse = {
  challenge_id: string;
  otp_expires_in: number;
  resend_after: number;
};

export type Category = {
  id: string;
  name: string;
  color: string;
  exclude_from_total: boolean;
  sort_order: number;
  archived_at: string | null;
};

export type Entry = {
  id: string;
  title: string;
  amount: number;
  category_id: string;
  spent_on: string;
  memo: string | null;
  is_excluded: boolean;
  effective_excluded: boolean;
  created_at: string;
  updated_at: string;
};

export type DashboardData = {
  month: string;
  total_included: number;
  total_excluded: number;
  previous_month: {
    month: string;
    total_included: number;
    diff: number | null;
    ratio: number | null;
  };
  today: { date: string; total_included: number };
  week: { from: string; to: string; total_included: number };
  categories: Array<{
    category_id: string;
    name: string;
    color: string;
    total_included: number;
    count: number;
  }>;
};

export type TrendData = {
  granularity: "month" | "year";
  points: Array<{ label: string; total_included: number; total_excluded: number }>;
};

export type Preset = {
  id: string;
  title: string;
  default_category_id: string | null;
  default_amount: number | null;
  default_is_excluded: boolean;
  sort_order: number;
  archived_at: string | null;
};
