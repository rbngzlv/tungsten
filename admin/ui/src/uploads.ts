import { useIsMutating } from '@tanstack/react-query';
import { createContext, useContext } from 'react';

// A file is uploaded as soon as it is picked, and its field has a value only
// once the upload is over. A record saved in between would be saved without
// the file, so the form waits.

// UploadForm names the form a field stands in: a form waits for its own
// uploads, not for one left behind on another page.
export const UploadForm = createContext('');

// useUploadKey marks an upload as one of the form's.
export const useUploadKey = () => ['upload', useContext(UploadForm)];

// useUploading reports whether an upload of the form is still running.
export const useUploading = () => useIsMutating({ mutationKey: useUploadKey() }) > 0;
