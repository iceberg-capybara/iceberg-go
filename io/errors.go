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

package io

import (
	"errors"
)

var ErrIOSchemeNotFound = errors.New("io scheme not registered")

var (
	// ErrSchemeAlreadyRegistered indicates that a registry already has a factory for a scheme.
	ErrSchemeAlreadyRegistered = errors.New("io scheme already registered")
	// ErrInvalidSchemeFactory indicates that an attempt was made to register a nil factory.
	ErrInvalidSchemeFactory = errors.New("io scheme factory is nil")
	// ErrNilFileIO indicates that a scheme factory returned nil without an error.
	ErrNilFileIO = errors.New("io scheme factory returned nil FileIO")
)
