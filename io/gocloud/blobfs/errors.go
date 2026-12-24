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

package blobfs

import (
	"errors"
)

// ErrEmptyObjectKey is returned by object location extractors when a URI names
// a bucket or container but no object key within it.
var ErrEmptyObjectKey = errors.New("object key is empty")

// ErrUnsupportedObjectAuthority is returned when this single-bucket FileIO is
// asked to access a URI for another bucket or container. Load a FileIO for that
// URI to access it; this backend does not route across authorities.
var ErrUnsupportedObjectAuthority = errors.New("object URI authority is not supported by this FileIO")
