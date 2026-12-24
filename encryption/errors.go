// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package encryption

import (
	"errors"
	"fmt"
	"io/fs"
)

var (
	// ErrKeyIDNotSupported is returned by [PlaintextEncryptionManager.NewEncryptedOutputFile]
	// when a caller supplies a non-empty keyID. Accepting the keyID but writing
	// plaintext would fail open: the caller believes the file is encrypted, but
	// no encryption is actually performed.
	ErrKeyIDNotSupported = errors.New("encryption: PlaintextEncryptionManager does not support a non-empty keyID; configure a real EncryptionManager")

	// ErrKeyMetadataNotSupported is returned by [PlaintextEncryptionManager.NewDecryptedInputFile]
	// when a caller supplies non-empty key metadata. Ignoring the metadata and
	// returning the raw bytes would fail open: the caller would silently read
	// encrypted bytes as if they were plaintext.
	ErrKeyMetadataNotSupported = errors.New("encryption: PlaintextEncryptionManager does not support non-empty key metadata; configure a real EncryptionManager")
)

// Sentinel errors returned by [KeyManagementClient] implementations. Callers
// should test with [errors.Is] rather than string matching.
var (
	// ErrUnknownKeyID is returned when a KMS client is asked to wrap or unwrap
	// with a key ID it does not know about.
	ErrUnknownKeyID = errors.New("encryption: unknown key ID")

	// ErrInvalidKeyLength is returned when a key or requested key length is not
	// valid for the underlying cipher (for example, a KEK that is not 16, 24,
	// or 32 bytes for AES, or a DEK request of length <= 0).
	ErrInvalidKeyLength = errors.New("encryption: invalid key length")

	// ErrCiphertextTooShort is returned when a wrapped key or encrypted payload
	// is smaller than the minimum required (e.g. the AES-GCM nonce prefix).
	ErrCiphertextTooShort = errors.New("encryption: ciphertext too short")

	// ErrAuthenticationFailed is returned when an authenticated decryption
	// primitive rejects its input (tampering, wrong key, or corruption).
	ErrAuthenticationFailed = errors.New("encryption: authentication failed")
)

var (
	// ErrKMSTypeNotFound is returned by [KMSRegistry.Load] when the
	// requested KMS has not been registered.
	ErrKMSTypeNotFound = errors.New("encryption: kms type not found")

	// ErrKMSAlreadyRegistered is returned when a factory name is already in use.
	ErrKMSAlreadyRegistered = errors.New("encryption: kms factory already registered")

	// ErrInvalidKMSRegistration is returned for an empty name or nil factory.
	ErrInvalidKMSRegistration = errors.New("encryption: invalid kms registration")
)

// Sentinel errors returned by [StandardEncryptionManager].
var (
	// ErrKeyIDRequired is returned by
	// [StandardEncryptionManager.NewEncryptedOutputFile] when keyID is empty.
	// StandardEncryptionManager always encrypts, so it requires the table's
	// encryption key ID; use [PlaintextEncryptionManager] for unencrypted
	// tables instead of passing an empty keyID here.
	ErrKeyIDRequired = errors.New("encryption: StandardEncryptionManager requires a non-empty keyID")

	// ErrKeyMetadataRequired is returned by
	// [StandardEncryptionManager.NewDecryptedInputFile] and
	// [StandardEncryptionManager.NewDecryptedInputFileWithLength] when
	// keyMetadata is empty. StandardEncryptionManager always decrypts, so it requires the
	// per-file key metadata produced by
	// [StandardEncryptionManager.NewEncryptedOutputFile].
	ErrKeyMetadataRequired = errors.New("encryption: StandardEncryptionManager requires non-empty key metadata")

	// ErrUnsupportedKeyMetadataVersion is returned when key metadata starts
	// with a version byte other than the one this package understands.
	ErrUnsupportedKeyMetadataVersion = errors.New("encryption: unsupported key metadata version")

	// ErrInvalidStreamHeader is returned when the AES GCM Stream header (the
	// "AGS1" magic and little-endian plain block length at the start of an
	// encrypted file, per the Iceberg AES GCM Stream spec) is missing,
	// truncated, or declares a block length other than the fixed 1 MiB.
	ErrInvalidStreamHeader = errors.New("encryption: invalid AES GCM Stream header")

	// ErrInvalidKeyMetadata is returned by
	// [StandardEncryptionManager.NewDecryptedInputFile] and
	// [StandardEncryptionManager.NewDecryptedInputFileWithLength] when key
	// metadata is not a well-formed StandardKeyMetadata record or fails basic
	// sanity checks (e.g. a truncated record, a missing or wrong-sized AAD
	// prefix, or a missing or impossible encrypted length). Key metadata is
	// untrusted input on a crypto read path, so it is validated rather than
	// trusted blindly.
	ErrInvalidKeyMetadata = errors.New("encryption: invalid key metadata")

	// ErrOutputFileClosed is returned by [standardOutputFile.Write] when
	// called after a successful Close. It wraps [fs.ErrClosed] so callers can
	// test with errors.Is(err, fs.ErrClosed). A Write after a failed flush or
	// a failed Close returns that original error instead.
	ErrOutputFileClosed = fmt.Errorf("encryption: write to closed StandardEncryptionManager output file: %w", fs.ErrClosed)

	// ErrBlockTruncated is returned by [standardInputFile.ReadAt] when the
	// underlying storage returns fewer ciphertext bytes for a block than its
	// recorded length requires, indicating the file was truncated at rest.
	// This is distinct from [ErrCiphertextTooShort], which [KeyManagementClient]
	// implementations use for a too-short wrapped key or KMS-encrypted
	// payload; keeping them separate lets a caller tell a malformed KMS blob
	// apart from a short block read.
	ErrBlockTruncated = errors.New("encryption: block truncated: read fewer ciphertext bytes than expected")
)
