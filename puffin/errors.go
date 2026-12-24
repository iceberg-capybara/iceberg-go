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

package puffin

import (
	"errors"
)

// ErrNotPuffinFile is returned by NewReader when the input does not carry a
// Puffin container: the file is too short to hold the header magic, or its
// leading bytes are not the Puffin magic. A file that starts with the magic
// but is truncated or has a broken footer is a damaged Puffin file and does
// NOT wrap this error. Callers that can still consume the payload by other
// means (e.g. a deletion vector addressed by content_offset) may test for it
// with errors.Is.
var ErrNotPuffinFile = errors.New("puffin: not a puffin file")
