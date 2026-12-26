const databaseName = "kkib-device";
const databaseVersion = 2;
const storeName = "keys";
const recordKey = "device";

export type DeviceKey = {
  privateKey: CryptoKey;
  publicJwk: JsonWebKey;
};

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(databaseName, databaseVersion);
    request.onupgradeneeded = () => {
      if (!request.result.objectStoreNames.contains(storeName)) {
        request.result.createObjectStore(storeName);
      }
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new Error("indexedDB open failed"));
  });
}

async function readStoredKey(): Promise<DeviceKey | undefined> {
  const database = await openDatabase();
  try {
    return await new Promise((resolve, reject) => {
      const transaction = database.transaction(storeName, "readonly");
      const request = transaction.objectStore(storeName).get(recordKey);
      request.onsuccess = () => resolve(request.result as DeviceKey | undefined);
      request.onerror = () => reject(request.error ?? new Error("indexedDB read failed"));
    });
  } finally {
    database.close();
  }
}

async function writeStoredKey(key: DeviceKey): Promise<void> {
  const database = await openDatabase();
  try {
    await new Promise<void>((resolve, reject) => {
      const transaction = database.transaction(storeName, "readwrite");
      transaction.objectStore(storeName).put(key, recordKey);
      transaction.oncomplete = () => resolve();
      transaction.onerror = () => reject(transaction.error ?? new Error("indexedDB write failed"));
    });
  } finally {
    database.close();
  }
}

async function createDeviceKey(): Promise<DeviceKey> {
  const extractablePair = await crypto.subtle.generateKey(
    { name: "ECDSA", namedCurve: "P-256" },
    true,
    ["sign", "verify"],
  );
  const exportedPublicJwk = await crypto.subtle.exportKey("jwk", extractablePair.publicKey);
  const publicJwk = {
    kty: "EC",
    crv: "P-256",
    x: exportedPublicJwk.x,
    y: exportedPublicJwk.y,
  };
  const privateJwk = await crypto.subtle.exportKey("jwk", extractablePair.privateKey);
  const privateKey = await crypto.subtle.importKey(
    "jwk",
    privateJwk,
    { name: "ECDSA", namedCurve: "P-256" },
    false,
    ["sign"],
  );
  const key = { privateKey, publicJwk };
  await writeStoredKey(key);
  return key;
}

let pendingDeviceKey: Promise<DeviceKey> | undefined;

export async function getOrCreateDeviceKey(): Promise<DeviceKey> {
  if (!pendingDeviceKey) {
    pendingDeviceKey = (async () => (await readStoredKey()) ?? (await createDeviceKey()))().catch(
      (error) => {
        pendingDeviceKey = undefined;
        throw error;
      },
    );
  }
  return pendingDeviceKey;
}

export async function clearDeviceKey(): Promise<void> {
  pendingDeviceKey = undefined;
  const database = await openDatabase();
  try {
    await new Promise<void>((resolve, reject) => {
      const transaction = database.transaction(storeName, "readwrite");
      transaction.objectStore(storeName).delete(recordKey);
      transaction.oncomplete = () => resolve();
      transaction.onerror = () => reject(transaction.error ?? new Error("indexedDB delete failed"));
    });
  } finally {
    database.close();
  }
}

function encodeBase64Url(input: Uint8Array): string {
  let binary = "";
  for (const byte of input) {
    binary += String.fromCharCode(byte);
  }
  return btoa(binary).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
}

function encodeJson(value: unknown): string {
  return encodeBase64Url(new TextEncoder().encode(JSON.stringify(value)));
}

export async function signProof(method: string, path: string): Promise<string> {
  const key = await getOrCreateDeviceKey();
  const header = encodeJson({ typ: "dpop+jwt", alg: "ES256", jwk: key.publicJwk });
  const payload = encodeJson({
    htm: method,
    htu: `${window.location.origin}${path}`,
    iat: Math.floor(Date.now() / 1000),
    jti: crypto.randomUUID(),
  });
  const signingInput = `${header}.${payload}`;
  const signature = await crypto.subtle.sign(
    { name: "ECDSA", hash: "SHA-256" },
    key.privateKey,
    new TextEncoder().encode(signingInput),
  );
  return `${signingInput}.${encodeBase64Url(new Uint8Array(signature))}`;
}
