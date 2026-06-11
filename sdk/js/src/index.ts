export type BaasClientOptions = {
  url: string;
  anonKey: string;
  accessToken?: string;
};

export type QueryResult<T> = {
  data: T | null;
  error: Error | null;
};

export function createClient(options: BaasClientOptions) {
  const baseUrl = options.url.replace(/\/$/, "");
  const restUrl = `${baseUrl}/v1/rest`;
  const storageUrl = `${baseUrl}/v1/storage`;
  const realtimeUrl = `${baseUrl}/v1/realtime`;

  function headers(extra?: HeadersInit): HeadersInit {
    const h: Record<string, string> = {
      apikey: options.anonKey,
      Authorization: `Bearer ${options.accessToken ?? options.anonKey}`,
    };
    return { ...h, ...extra };
  }

  return {
    url: baseUrl,
    restUrl,
    storageUrl,
    realtimeUrl,

    from<T = Record<string, unknown>>(table: string) {
      const tableUrl = `${restUrl}/${table}`;

      return {
        async select(columns = "*"): Promise<QueryResult<T[]>> {
          try {
            const res = await fetch(`${tableUrl}?select=${columns}`, {
              headers: headers({ Accept: "application/json" }),
            });
            if (!res.ok) {
              return { data: null, error: new Error(await res.text()) };
            }
            return { data: (await res.json()) as T[], error: null };
          } catch (err) {
            return { data: null, error: err as Error };
          }
        },
      };
    },

    auth: {
      async signUp(payload: { email: string; password: string }) {
        // Auth service lands in MVP phase 2 of implementation
        return { data: null, error: new Error(`auth not implemented: ${payload.email}`) };
      },

      async signInWithPassword(payload: { email: string; password: string }) {
        return { data: null, error: new Error(`auth not implemented: ${payload.email}`) };
      },
    },

    storage: {
      from(bucket: string) {
        return {
          async upload(path: string, _file: Blob | File) {
            return {
              data: null,
              error: new Error(`storage not implemented: ${bucket}/${path}`),
            };
          },
        };
      },
    },

    channel(name: string) {
      return {
        on(_event: string, _handler: (payload: unknown) => void) {
          console.warn(`realtime not implemented: ${name}`);
          return () => undefined;
        },
      };
    },
  };
}

export type BaasClient = ReturnType<typeof createClient>;
