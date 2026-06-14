// Package rights enumerates the fine-grained rights this service declares to the
// holistic rights standard. Each constant is the Linux group backing one permission in
// permissions/myservice.json — keep the two in sync. Enforcement uses auth.User.Can,
// i.e. the standard rule: isAdmin || group ∈ groups. A host without privleg has empty
// hp_* groups, so non-admins resolve to admin-only.
package rights

// GroupDemo backs permissions/myservice.json → demo:access. Members (and admins) may
// read the privileged data and run the example action.
const GroupDemo = "hp_myservice_demo"
